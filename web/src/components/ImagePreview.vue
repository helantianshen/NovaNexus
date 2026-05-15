<script setup lang="ts">
defineProps<{ url: string }>()
defineEmits<{ close: [] }>()
</script>

<template>
  <div class="overlay" @click.self="$emit('close')">
    <div class="preview-box">
      <button class="close" @click="$emit('close')">✕</button>
      <img :src="url" alt="Preview" />
    </div>
  </div>
</template>

<style scoped>
.overlay { position: fixed; inset: 0; background: rgba(0,0,0,.85); z-index: 1000; display: flex; align-items: center; justify-content: center; }
.preview-box { position: relative; max-width: 90vw; max-height: 90vh; }
.preview-box img { max-width: 90vw; max-height: 90vh; border-radius: 8px; object-fit: contain; }
.close { position: absolute; top: -36px; right: 0; background: none; border: none; color: #fff; font-size: 28px; cursor: pointer; }
</style>
