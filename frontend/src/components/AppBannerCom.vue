<template>
  <swiper
    :slides-per-view="1"
    :loop="true"
    :autoplay="{ delay: 3000 }"
    class="banner-slider"
  >
    <swiper-slide v-for="(banner, index) in banners" :key="index">
      <img :src="banner.image" :alt="banner.title" class="banner-img" />
    </swiper-slide>
  </swiper>
</template>

<script setup>
import { Swiper, SwiperSlide } from 'swiper/vue'
import 'swiper/swiper-bundle.css'
import banner1 from '../assets/banner1.jpg'
import banner2 from '../assets/banner2.jpg'
import banner3 from '../assets/banner3.jpg'

const banners = [
  { image: banner1, title: 'Banner 1' },
  { image: banner2, title: 'Banner 2' },
  { image: banner3, title: 'Banner 3' }
]
</script>

<style scoped>



.banner-slider {
  width: 60%;
  height: 400px;
  display: flex;
  position: relative;
  border-radius: 40px;


}
.banner-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
</style>
