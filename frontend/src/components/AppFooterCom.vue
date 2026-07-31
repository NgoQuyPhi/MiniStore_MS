<template>
  <footer class="footer">
    <div class="footer-container">
      <!-- Logo + mô tả -->
      <div class="footer-left">
        <div class="logo">M</div>
        <p>Cửa hàng tiện lợi trực tuyến — giao hàng siêu tốc tận nơi trong 30 phút.</p>
      </div>

      <!-- Hỗ trợ -->
      <div class="footer-middle">
        <h4>HỖ TRỢ</h4>
        <ul>
          <li>Chính sách giao hàng</li>
          <li>Đổi trả & hoàn tiền</li>
          <li>Câu hỏi thường gặp</li>
          <li>Liên hệ chúng tôi</li>
        </ul>
      </div>

      <!-- Liên hệ -->
      <div class="footer-right">
        <h4>LIÊN HỆ</h4>
        <p><strong>1800 6789</strong> (miễn phí)</p>
        <p>6:00 – 23:00 mỗi ngày</p>
      </div>
    </div>

    <!-- Copyright -->
    <div class="footer-bottom">
      © 2026 Tiện Đây. Tất cả quyền được bảo lưu.
    </div>
  </footer>
</template>

<script setup>
// Không cần logic phức tạp, đây là static footer
</script>

<style scoped>
.footer {
  background: #222;
  color: #fff;
  padding: 40px 20px 20px;
  font-size: 14px;
}

.footer-container {
  left: 20%;
  position: relative;
  display: flex;
  justify-content: space-between;
  margin-bottom: 20px;
  width:60%;
  border: 1px solid #444;
}

.footer-left, .footer-middle, .footer-right {
  flex: 1;
  min-width: 20%;
  margin: 10px;
}

.logo {
  width: 40px;
  height: 40px;
  background: orange;
  color: #fff;
  font-weight: bold;
  font-size: 20px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 10px;
}

.footer-middle h4, .footer-right h4 {
  color: orange;
  margin-bottom: 10px;
}

.footer-middle ul {
  list-style: none;
  padding: 0;
}

.footer-middle li {
  margin: 6px 0;
  cursor: pointer;
}

.footer-middle li:hover {
  text-decoration: underline;
}

.footer-bottom {
  text-align: center;
  border-top: 1px solid #444;
  padding-top: 10px;
  font-size: 12px;
  color: #aaa;
}
</style>
