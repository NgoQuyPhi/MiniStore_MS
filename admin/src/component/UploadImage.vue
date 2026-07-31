<template>
  <div>
    <input type="file" @change="onFileChange" />
    <button @click="uploadImage">Upload</button>
  </div>
</template>

<script setup>
import { ref } from 'vue'

const selectedFile = ref(null)

function onFileChange(event) {
  selectedFile.value = event.target.files[0]
}

async function uploadImage() {
  if (!selectedFile.value) {
    alert("Vui lòng chọn ảnh trước")
    return
  }

  const formData = new FormData()
  formData.append("image", selectedFile.value)

  const res = await fetch("http://localhost:9090/admin/upload", {
    method: "PUT",
    body: formData
  })

  const data = await res.json()
  console.log("Kết quả upload:", data)
}
</script>
