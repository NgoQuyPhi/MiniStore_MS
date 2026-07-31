<template>
  <section class="card">
    <div class="card-title">
      <span class="eyebrow">01</span>
      <h2>Thông tin giao hàng</h2>
    </div>

    <div class="field-grid">
      <label class="field">
        <span>Họ và tên</span>
        <input
          type="text"
          placeholder="Nguyễn Văn A"
          :value="modelValue.fullName"
          @input="update('fullName', $event.target.value)"
        />
      </label>

      <label class="field">
        <span>Số điện thoại</span>
        <input
          type="tel"
          placeholder="09xx xxx xxx"
          :value="modelValue.phone"
          @input="update('phone', $event.target.value)"
        />
      </label>

      <label class="field field-full">
        <span>Địa chỉ</span>
        <input
          type="text"
          placeholder="Số nhà, tên đường"
          :value="modelValue.address"
          @input="update('address', $event.target.value)"
        />
      </label>

      <label class="field field-full">
        <span>Thành phố</span>
        <input
          type="text"
          placeholder="Hà Nội"
          :value="modelValue.city"
          @input="update('city', $event.target.value)"
        />
      </label>


      <label class="field field-full">
        <span>Ghi chú cho đơn hàng (không bắt buộc)</span>
        <textarea
          rows="2"
          placeholder="Ví dụ: giao giờ hành chính, gọi trước khi đến..."
          :value="modelValue.note"
          @input="update('note', $event.target.value)"
        ></textarea>
      </label>
    </div>
  </section>
</template>

<script setup>

const props = defineProps({
  modelValue: {
    type: Object,
    required: true
  }
})

const emit = defineEmits(['update:modelValue'])

function update(field, value) {
  emit('update:modelValue', { ...props.modelValue, [field]: value })
}
</script>

<style scoped>
.card {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 16px;
  padding: 24px;
}

.card-title {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 18px;
}

.eyebrow {
  font-family: 'IBM Plex Mono', monospace;
  font-size: 12px;
  color: var(--amber);
  letter-spacing: 0.05em;
}

.card-title h2 {
  font-family: 'Fraunces', serif;
  font-weight: 600;
  font-size: 18px;
  color: var(--ink);
}

.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.field-full {
  grid-column: 1 / -1;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 13px;
  color: var(--muted);
}

.field input,
.field textarea {
  font-family: 'Inter', sans-serif;
  font-size: 14px;
  color: var(--ink);
  padding: 10px 12px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper);
  outline: none;
  transition: border-color .15s ease, background .15s ease;
  resize: none;
}

.field input:focus,
.field textarea:focus {
  border-color: var(--amber);
  background: var(--panel);
}

.field input::placeholder,
.field textarea::placeholder {
  color: #B7AF9F;
}

@media (max-width: 560px) {
  .field-grid { grid-template-columns: 1fr; }
}
</style>
