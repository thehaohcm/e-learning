<template>
  <div>
    <div class="mb-3">
      <h2 class="fw-bold mb-0"><i class="bi bi-youtube text-danger"></i> Bilingual Flow: YouTube Shadowing</h2>
      <small class="text-muted">Extension cho trình duyệt: học tiếng Anh ngay trên YouTube, nghe từng câu Anh rồi đến bản dịch Việt để luyện shadowing.</small>
    </div>

    <div class="card border-0 shadow-sm mb-3">
      <div class="card-body">
        <h6 class="fw-bold mb-2">Extension làm gì?</h6>
        <ul class="small mb-0 ps-3">
          <li>Lấy phụ đề tiếng Anh của video và gom thành <b>từng câu hoàn chỉnh</b>.</li>
          <li>Bản dịch tiếng Việt lấy từ <b>phụ đề tiếng Việt của YouTube</b> (miễn phí). Nếu muốn dịch tự nhiên hơn, có thể dùng AI (Gemini API key hoặc endpoint OpenAI-compatible như 9Router).</li>
          <li><b>Nghe xen kẽ</b>: video phát hết câu tiếng Anh, tự dừng, đọc câu tiếng Việt rồi chờ bạn bấm phím.</li>
          <li>Danh sách phụ đề bên cạnh video: tự cuộn, tô sáng câu đang phát, bấm vào câu nào thì video tua tới câu đó.</li>
          <li>Không cần cài giọng đọc: máy không có giọng tiếng Việt thì extension tự dùng giọng online.</li>
        </ul>
      </div>
    </div>

    <div class="row g-3 mb-3">
      <!-- Chrome & Chromium-based -->
      <div class="col-md-6">
        <div class="card border-0 shadow-sm h-100">
          <div class="card-body d-flex flex-column">
            <h5 class="fw-bold"><i class="bi bi-browser-chrome text-primary"></i> Chrome, Edge, Brave, Cốc Cốc</h5>
            <ol class="small ps-3 flex-grow-1">
              <li>Tải file zip bên dưới và <b>giải nén</b>. Bạn sẽ có thư mục <code>bilingual-flow</code>.</li>
              <li>Mở <code>chrome://extensions</code> (Edge: <code>edge://extensions</code>) và bật <b>Developer mode</b>.</li>
              <li>Bấm <b>Load unpacked</b> → chọn thư mục <code>bilingual-flow</code> vừa giải nén.</li>
              <li>Mở một video YouTube có phụ đề tiếng Anh: panel <b>Bilingual Flow</b> sẽ hiện bên cạnh video.</li>
            </ol>
            <p class="small text-muted mb-2">Đừng xoá thư mục sau khi cài, vì Chrome chạy extension trực tiếp từ thư mục đó.</p>
            <a :href="files.chrome" download class="btn btn-primary align-self-start">
              <i class="bi bi-download"></i> Tải bản Chrome (.zip)
            </a>
          </div>
        </div>
      </div>

      <!-- Firefox -->
      <div class="col-md-6">
        <div class="card border-0 shadow-sm h-100">
          <div class="card-body d-flex flex-column">
            <h5 class="fw-bold"><i class="bi bi-browser-firefox text-warning"></i> Firefox (128 trở lên)</h5>
            <ol class="small ps-3 flex-grow-1">
              <li>Tải file zip bên dưới (<b>không cần giải nén</b>).</li>
              <li>Mở <code>about:debugging#/runtime/this-firefox</code> → <b>Load Temporary Add-on…</b> → chọn file zip vừa tải.</li>
              <li>Bấm icon <b>BF</b> trên thanh công cụ → <b>Cấp quyền truy cập</b> (Firefox yêu cầu bạn tự cho phép truy cập YouTube).</li>
              <li>Tải lại (F5) tab YouTube.</li>
            </ol>
            <p class="small text-muted mb-2">Cài theo cách này là cài tạm thời: tắt Firefox thì extension mất và phải cài lại.</p>
            <a :href="files.firefox" download class="btn btn-warning align-self-start">
              <i class="bi bi-download"></i> Tải bản Firefox (.zip)
            </a>
          </div>
        </div>
      </div>
    </div>

    <div class="card border-0 shadow-sm mb-3">
      <div class="card-body">
        <h6 class="fw-bold mb-2"><i class="bi bi-keyboard"></i> Cách dùng</h6>
        <p class="small mb-2">Trên panel, bấm <b>▶ Nghe xen kẽ Anh-Việt</b>. Mỗi câu: tiếng Anh → dừng → đọc tiếng Việt → chờ bạn:</p>
        <div class="table-responsive">
          <table class="table table-sm small mb-2 align-middle">
            <tbody>
              <tr v-for="k in keys" :key="k.key">
                <td style="width: 3rem"><kbd>{{ k.key }}</kbd></td>
                <td>{{ k.text }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <ul class="small text-muted mb-0 ps-3">
          <li>Bấm vào một câu trong danh sách để tua video tới câu đó.</li>
          <li><b>🔁 Lặp 1 câu</b> lặp mãi một câu để luyện nói theo. <b>Nghỉ để nhại lại</b> thêm vài giây im lặng sau mỗi câu.</li>
          <li>Không muốn dừng sau mỗi câu thì bỏ tick ô <i>"Dừng sau mỗi câu…"</i>.</li>
        </ul>
      </div>
    </div>

    <div class="card border-0 shadow-sm">
      <div class="card-body small">
        <h6 class="fw-bold mb-2"><i class="bi bi-info-circle"></i> Lưu ý</h6>
        <ul class="mb-0 ps-3">
          <li><b>Nguồn dịch mặc định là YouTube</b> nên không cần API key. Video không có phụ đề Việt và YouTube cũng không tự dịch được thì mới cần AI: mở mục <i>Cài đặt AI dịch</i> trên panel hoặc trong popup của extension.</li>
          <li>API key bạn nhập chỉ lưu trong trình duyệt của bạn và chỉ gửi tới nhà cung cấp AI bạn chọn.</li>
          <li>Bản hiện tại: <b>{{ version }}</b>. Có bản mới thì tải lại file zip, giải nén đè lên thư mục cũ, rồi bấm <b>↻ Reload</b> ở trang extensions.</li>
        </ul>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
// Static download page (English topic only). The zip files live in
// web/public/downloads/ and are served directly by nginx.
const version = '1.0.0'
const files = {
  chrome: `/downloads/bilingual-flow-chrome.zip?v=${version}`,
  firefox: `/downloads/bilingual-flow-firefox.zip?v=${version}`,
}
const keys = [
  { key: 'N', text: 'Nghe câu tiếp theo' },
  { key: 'P', text: 'Quay lại câu trước' },
  { key: 'R', text: 'Nghe lại câu vừa rồi (tiếng Anh + tiếng Việt)' },
  { key: 'S', text: 'Dừng hẳn: tắt giọng đọc và dừng video' },
]
</script>
