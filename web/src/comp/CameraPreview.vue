<template>
  <div class="relative h-full w-full">
    <video ref="videoEl" class="h-full w-full bg-black object-contain" muted autoplay playsinline :controls="controls" />
    <span
      v-if="failed"
      class="absolute inset-0 flex items-center justify-center bg-black text-sm tracking-[0.08em] text-[#5b6572]"
    >
      {{ $t('monitor.no_signal') }}
    </span>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'

const props = defineProps({
  src: { type: String, required: true },
  controls: { type: Boolean, default: false },
})

const videoEl = ref(null)
const failed = ref(false)
let hls = null

onMounted(async () => {
  const { default: Hls } = await import('hls.js')
  const video = videoEl.value

  video.muted = true

  if (Hls.isSupported()) {
    hls = new Hls({ liveSyncDurationCount: 3 })
    hls.loadSource(props.src)
    hls.attachMedia(video)
    hls.on(Hls.Events.MANIFEST_PARSED, () => {
      video.play().catch(() => {})
    })
    hls.on(Hls.Events.ERROR, (_, data) => {
      if (data.fatal) {
        failed.value = true
      }
    })
  } else {
    video.src = props.src
    video.play().catch(() => {})
  }
})

onBeforeUnmount(() => {
  if (hls) {
    hls.destroy()
  }
})
</script>
