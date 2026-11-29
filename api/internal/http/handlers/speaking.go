package handlers

import (
	"bytes"
	"context"
	"errors"
	"math/rand"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"mvp-lang-app/internal/ai"
	"mvp-lang-app/internal/tts"

	"github.com/gin-gonic/gin"
)

// Daily Speaking (English): bilingual podcast scripts the learner listens to
// and repeats. Scripts are written by the AI (POST /speaking/generate) or
// pasted from another AI (POST /speaking). The browser parses the script and
// fetches each line's audio from GET /speaking-tts in the right voice.

type speakingEpisode struct {
	ID        int64     `gorm:"primaryKey" json:"id"`
	UserID    int64     `gorm:"column:user_id" json:"-"`
	Episode   int       `json:"episode"`
	Title     string    `json:"title"`
	Topic     string    `json:"topic"`
	Script    string    `json:"script,omitempty"`
	Source    string    `json:"source"`
	Pos       int       `json:"pos"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (speakingEpisode) TableName() string { return "speaking_episodes" }

const (
	maxSpeakingScript = 60000
	maxSpeakingTopic  = 300
)

// voices of the player: HOST speaks Vietnamese, English words inside HOST
// lines use host_en; A is male, B is female.
var speakingVoices = map[string]string{
	"host":    "vi-VN-HoaiMyNeural",
	"host_en": "en-US-AriaNeural",
	"a":       "en-US-GuyNeural",
	"b":       "en-US-JennyNeural",
}

var (
	reSpeakingTitle = regexp.MustCompile(`(?i)T[ậa]p\s*(\d+)\s*[–\-—:]\s*(?:Ch[ủu]\s*đ[ềe]\s*:\s*)?(.+)`)
	reSpeakingPart3 = regexp.MustCompile(`(?i)Ph[ầa]n\s*3`)
	reNumbered      = regexp.MustCompile(`^\s*\d+\s*[.)]\s*(.+)$`)
)

var weekdaysVI = []string{"Chủ nhật", "Thứ Hai", "Thứ Ba", "Thứ Tư", "Thứ Năm", "Thứ Sáu", "Thứ Bảy"}

// speakingTitle reads "Tập 3 – Chủ đề: ..." from the first lines of a script.
func speakingTitle(script string) (int, string) {
	for i, line := range strings.Split(script, "\n") {
		if i > 6 {
			break
		}
		l := strings.Trim(strings.TrimSpace(line), "#*_ ")
		if m := reSpeakingTitle.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[1])
			return n, clip(strings.Trim(m[2], "*_ "), 200)
		}
	}
	return 0, ""
}

// speakingKeySentences returns the numbered sentences of "Phần 3".
func speakingKeySentences(script string) []string {
	loc := reSpeakingPart3.FindStringIndex(script)
	if loc == nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(script[loc[1]:], "\n") {
		if m := reNumbered.FindStringSubmatch(line); m != nil {
			s := strings.TrimSpace(strings.ReplaceAll(m[1], "*", ""))
			if s != "" {
				out = append(out, clip(s, 200))
			}
		}
		if len(out) >= 8 {
			break
		}
	}
	return out
}

func (h *Handler) nextSpeakingEpisode(uid int64) int {
	var n int
	h.DB.Raw(`SELECT COALESCE(MAX(episode), 0) FROM speaking_episodes WHERE user_id = ?`, uid).Scan(&n)
	return n + 1
}

// SpeakingPrompt: GET /api/speaking-prompt -> {"prompt": "..."} (to copy into another AI)
func (h *Handler) SpeakingPrompt(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"prompt": ai.SpeakingRules + ai.SpeakingTopicLine, "ai": h.AI.Enabled(), "tts": h.TTS.Enabled()})
}

// SpeakingList: GET /api/speaking -> {"episodes": [...]} without scripts
func (h *Handler) SpeakingList(c *gin.Context) {
	var rows []speakingEpisode
	if err := h.DB.Select("id", "episode", "title", "topic", "source", "pos", "done", "created_at", "updated_at").
		Where("user_id = ?", userID(c)).Order("id DESC").Limit(200).Find(&rows).Error; err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"episodes": rows})
}

// SpeakingGet: GET /api/speaking/:id
func (h *Handler) SpeakingGet(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var e speakingEpisode
	if err := h.DB.Where("id = ? AND user_id = ?", id, userID(c)).Limit(1).Find(&e).Error; err != nil {
		internal(c, err)
		return
	}
	if e.ID == 0 {
		abort(c, http.StatusNotFound, "episode not found")
		return
	}
	c.JSON(http.StatusOK, e)
}

type speakingGenerateReq struct {
	Topic   string `json:"topic"`
	Weekday *int   `json:"weekday"` // 0 = Sunday ... 6 = Saturday, in the learner's time zone
	Model   string `json:"model"`
}

// SpeakingGenerate: POST /api/speaking/generate {topic?, weekday?, model?}
// The AI writes the next episode; up to 3 key sentences of the last two
// episodes are woven in for review. Returns the saved episode.
func (h *Handler) SpeakingGenerate(c *gin.Context) {
	var req speakingGenerateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err)
		return
	}
	if !h.AI.Enabled() {
		abort(c, http.StatusServiceUnavailable, ai.ErrNotConfigured.Error())
		return
	}
	uid := userID(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 170*time.Second)
	defer cancel()
	model := strings.TrimSpace(req.Model)
	if model != "" && !h.chatModelAllowed(ctx, model) {
		abort(c, http.StatusBadRequest, "that model is not available")
		return
	}

	r := ai.SpeakingRequest{Episode: h.nextSpeakingEpisode(uid), Topic: clip(req.Topic, maxSpeakingTopic)}
	if req.Weekday != nil && *req.Weekday >= 0 && *req.Weekday <= 6 {
		r.Weekday = weekdaysVI[*req.Weekday]
	}
	var last []speakingEpisode
	h.DB.Select("script").Where("user_id = ?", uid).Order("id DESC").Limit(2).Find(&last)
	var pool []string
	for _, e := range last {
		pool = append(pool, speakingKeySentences(e.Script)...)
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	if len(pool) > 3 {
		pool = pool[:3]
	}
	r.Review = pool

	script, err := h.AI.GenerateSpeaking(ctx, model, r)
	if err != nil {
		if errors.Is(err, ai.ErrNotConfigured) {
			abort(c, http.StatusServiceUnavailable, err.Error())
			return
		}
		abort(c, http.StatusBadGateway, "AI could not write the episode, please try again")
		return
	}
	if !strings.Contains(script, "HOST") {
		abort(c, http.StatusBadGateway, "AI returned an unexpected format, please try again")
		return
	}
	h.saveSpeaking(c, uid, r.Episode, r.Topic, clip(script, maxSpeakingScript), "ai")
}

type speakingCreateReq struct {
	Script string `json:"script"`
	Topic  string `json:"topic"`
}

// SpeakingCreate: POST /api/speaking {script, topic?}: save a script pasted from another AI.
func (h *Handler) SpeakingCreate(c *gin.Context) {
	var req speakingCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err)
		return
	}
	script := strings.TrimSpace(req.Script)
	if script == "" {
		abort(c, http.StatusBadRequest, "dán kịch bản vào trước đã")
		return
	}
	if len(script) > maxSpeakingScript {
		abort(c, http.StatusBadRequest, "kịch bản quá dài")
		return
	}
	uid := userID(c)
	h.saveSpeaking(c, uid, h.nextSpeakingEpisode(uid), clip(req.Topic, maxSpeakingTopic), script, "paste")
}

func (h *Handler) saveSpeaking(c *gin.Context, uid int64, episode int, topic, script, source string) {
	n, title := speakingTitle(script)
	if n > 0 && source == "paste" {
		episode = n
	}
	if title == "" {
		title = topic
	}
	if title == "" {
		title = "Daily Speaking"
	}
	if topic == "" {
		topic = title
	}
	now := time.Now().UTC()
	e := speakingEpisode{UserID: uid, Episode: episode, Title: title, Topic: topic, Script: script, Source: source, CreatedAt: now, UpdatedAt: now}
	if err := h.DB.Create(&e).Error; err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

type speakingPatchReq struct {
	Pos   *int    `json:"pos"`
	Done  *bool   `json:"done"`
	Title *string `json:"title"`
}

// SpeakingUpdate: PATCH /api/speaking/:id {pos?, done?, title?}: listening progress / rename.
func (h *Handler) SpeakingUpdate(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req speakingPatchReq
	if err := c.ShouldBindJSON(&req); err != nil {
		bad(c, err)
		return
	}
	set := map[string]any{"updated_at": time.Now().UTC()}
	if req.Pos != nil && *req.Pos >= 0 {
		set["pos"] = *req.Pos
	}
	if req.Done != nil {
		set["done"] = *req.Done
	}
	if req.Title != nil {
		if t := clip(*req.Title, 200); t != "" {
			set["title"] = t
		}
	}
	res := h.DB.Model(&speakingEpisode{}).Where("id = ? AND user_id = ?", id, userID(c)).Updates(set)
	if res.Error != nil {
		internal(c, res.Error)
		return
	}
	if res.RowsAffected == 0 {
		abort(c, http.StatusNotFound, "episode not found")
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// SpeakingDelete: DELETE /api/speaking/:id
func (h *Handler) SpeakingDelete(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	res := h.DB.Where("id = ? AND user_id = ?", id, userID(c)).Delete(&speakingEpisode{})
	if res.Error != nil {
		internal(c, res.Error)
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": res.RowsAffected})
}

// SpeakingTTS: GET /api/speaking-tts?v=host|host_en|a|b&text=... -> audio/wav
// One sentence at a time (up to tts.MaxSpeakText characters).
func (h *Handler) SpeakingTTS(c *gin.Context) {
	voice, ok := speakingVoices[c.Query("v")]
	if !ok {
		abort(c, http.StatusBadRequest, "unknown voice")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 30*time.Second)
	defer cancel()
	wav, err := h.TTS.Speak(ctx, voice, c.Query("text"))
	if err != nil {
		if errors.Is(err, tts.ErrUnavailable) {
			abort(c, http.StatusServiceUnavailable, err.Error())
			return
		}
		abort(c, http.StatusBadGateway, "could not read this sentence")
		return
	}
	c.Header("Content-Type", "audio/wav")
	c.Header("Cache-Control", "private, max-age=604800")
	http.ServeContent(c.Writer, c.Request, "line.wav", time.Time{}, bytes.NewReader(wav))
}
