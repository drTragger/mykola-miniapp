<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  item: { type: Object, required: true },
  isNew: { type: Boolean, default: false }
})
defineEmits(['remove'])

const SOURCES = {
  sonarr: ['Sonarr', 'pi-desktop'],
  radarr: ['Radarr', 'pi-video'],
  prowlarr: ['Prowlarr', 'pi-search'],
  jellyseerr: ['Jellyseerr', 'pi-inbox'],
  qbittorrent: ['Торент', 'pi-download'],
  ups: ['UPS', 'pi-bolt'],
  disk: ['Диск', 'pi-database'],
  temperature: ['Температура', 'pi-gauge'],
  backup: ['Бекап', 'pi-save'],
  system: ['Система', 'pi-server']
}
const MEDIA = ['sonarr', 'radarr', 'jellyseerr', 'qbittorrent']
const TONES = {
  success: { tile: 'bg-green/15 text-green', label: 'text-green' },
  warning: { tile: 'bg-orange/15 text-orange', label: 'text-orange' },
  critical: { tile: 'bg-red-500/20 text-red-300', label: 'text-red-300' },
  info: { tile: 'bg-primary/15 text-primary', label: 'text-primary' }
}

const time = new Intl.DateTimeFormat('uk', { hour: '2-digit', minute: '2-digit' })

const source = computed(() => SOURCES[props.item.source] ?? ['Mykola', 'pi-bell'])
const tone = computed(() => TONES[props.item.level] ?? TONES.info)
const imageFailed = ref(false)

// The icon and colour already say what the leading emoji does in the push.
const title = computed(() => props.item.title.replace(/^[\p{Extended_Pictographic}\uFE0F\u200D\s]+/u, ''))

// For films and episodes the name matters most, for alerts what happened.
const nameFirst = computed(() => MEDIA.includes(props.item.source) && Boolean(props.item.body))
const lines = computed(() => props.item.body.split('\n'))
// The temperature script puts the host name in the title and the event in the body.
const bodyOnly = computed(() => props.item.source === 'temperature' && Boolean(props.item.body))
const heading = computed(() => {
  if (bodyOnly.value) return props.item.body[0].toUpperCase() + props.item.body.slice(1)
  return nameFirst.value ? lines.value[0] : title.value
})
const details = computed(() => {
  if (bodyOnly.value) return ''
  return nameFirst.value ? lines.value.slice(1).join('\n') : props.item.body
})
</script>

<template>
  <li
    class="flex gap-3 rounded-2xl border bg-panel p-3"
    :class="item.level === 'critical' ? 'border-red-500/40' : 'border-white/10'"
  >
    <img
      v-if="item.image && !imageFailed"
      :src="item.image"
      alt=""
      loading="lazy"
      referrerpolicy="no-referrer"
      class="w-14 h-[84px] shrink-0 rounded-lg object-cover bg-white/5"
      @error="imageFailed = true"
    />
    <div v-else class="w-11 h-11 shrink-0 rounded-xl flex items-center justify-center" :class="tone.tile">
      <i :class="['pi', source[1], 'text-lg']"></i>
    </div>

    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-1.5 text-xs text-white/50">
        <span v-if="isNew" class="w-2 h-2 rounded-full bg-primary" role="img" aria-label="Нове"></span>
        <span>{{ source[0] }}</span>
        <span aria-hidden="true">·</span>
        <time :datetime="new Date(item.createdAt * 1000).toISOString()">{{
          time.format(item.createdAt * 1000)
        }}</time>
      </div>
      <div class="mt-0.5 font-semibold leading-snug [overflow-wrap:anywhere]">{{ heading }}</div>
      <div v-if="nameFirst" class="mt-0.5 text-sm" :class="tone.label">{{ title }}</div>
      <div v-if="details" class="mt-0.5 text-sm text-white/65 whitespace-pre-line [overflow-wrap:anywhere]">
        {{ details }}
      </div>
    </div>

    <button
      type="button"
      class="shrink-0 -mt-1.5 -mr-1.5 w-11 h-11 rounded-xl text-white/40 active:bg-white/10"
      :aria-label="`Видалити: ${heading}`"
      @click="$emit('remove', item.id)"
    >
      <i class="pi pi-trash text-sm"></i>
    </button>
  </li>
</template>
