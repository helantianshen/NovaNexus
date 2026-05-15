<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useBlurHash } from '@/composables/useBlurHash'

const props = defineProps<{ message: any; isMine: boolean }>()
const emit = defineEmits<{ preview: [url: string] }>()
const { toDataURL } = useBlurHash()

const blurDataUrl = ref('')
const thumbLoaded = ref(false)

onMounted(() => {
  if (props.message.content_type === 2) {
    const parts = props.message.content.split('|')
    const blurHash = parts[2] || ''
    if (blurHash && blurHash.length < 40) {
      try { blurDataUrl.value = toDataURL(blurHash) } catch {}
    }
  }
})

function parseImageContent(): { thumb: string; original: string; blurHash: string; dims: string } | null {
  if (props.message.content_type !== 2) return null
  const parts = props.message.content.split('|')
  return { thumb: parts[0] || '', original: parts[1] || '', blurHash: parts[2] || '', dims: parts[3] || '' }
}

function formatTime(iso: string) {
  const d = new Date(iso)
  return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}
</script>

<template>
  <div class="msg-row" :class="{ mine: isMine }">
    <div class="bubble" :class="{ mine: isMine, image: message.content_type === 2 }">
      <!-- Image message -->
      <template v-if="message.content_type === 2 && parseImageContent()">
        <div class="img-wrap" @click="emit('preview', parseImageContent()!.original)">
          <div v-if="blurDataUrl && !thumbLoaded" class="blur-placeholder">
            <img :src="blurDataUrl" alt="" class="blur-img" />
          </div>
          <img
            :src="parseImageContent()!.thumb"
            :alt="parseImageContent()!.dims"
            class="thumb-img"
            :class="{ loaded: thumbLoaded }"
            @load="thumbLoaded = true"
            loading="lazy"
          />
        </div>
        <div class="img-meta">{{ parseImageContent()!.dims }}</div>
      </template>
      <!-- Text message -->
      <template v-else>
        <div class="text">{{ message.content }}</div>
      </template>
    </div>
    <div class="time">
      {{ formatTime(message.created_at) }}
      <span v-if="isMine" class="msg-status" :class="'s' + message.status">
        {{ message.status === 3 ? '✓✓' : message.status === 2 ? '✓✓' : '✓' }}
      </span>
    </div>
  </div>
</template>

<style scoped>
.msg-row { display: flex; flex-direction: column; margin-bottom: 8px; max-width: 70%; }
.msg-row.mine { align-self: flex-end; align-items: flex-end; }
.bubble { padding: 10px 14px; border-radius: 16px; background: #fff; box-shadow: 0 1px 3px rgba(0,0,0,.08); font-size: 15px; line-height: 1.5; }
.bubble.mine { background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; }
.bubble.image { padding: 4px; background: none; box-shadow: none; border-radius: 12px; overflow: hidden; }
.bubble.image.mine { background: none; }
.img-wrap { position: relative; cursor: pointer; max-width: 240px; border-radius: 10px; overflow: hidden; }
.blur-placeholder { position: absolute; inset: 0; z-index: 0; }
.blur-img { width: 100%; height: 100%; object-fit: cover; filter: blur(20px) scale(1.1); }
.thumb-img { position: relative; z-index: 1; width: 100%; display: block; opacity: 0; transition: opacity .3s; }
.thumb-img.loaded { opacity: 1; }
.img-meta { font-size: 11px; color: #aaa; margin-top: 4px; padding-left: 4px; }
.time { font-size: 11px; color: #bbb; margin-top: 2px; padding: 0 4px; }
.msg-status { margin-left: 4px; font-size: 10px; }
.msg-status.s1 { color: #bbb; }
.msg-status.s2 { color: #bbb; }
.msg-status.s3 { color: #667eea; }
.text { word-break: break-word; white-space: pre-wrap; }
</style>
