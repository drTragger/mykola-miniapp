<script setup>
const active = defineModel({ type: String, required: true })

const items = [
  { key: 'overview', label: 'Огляд', icon: 'pi-chart-line' },
  { key: 'ups', label: 'UPS', icon: 'pi-bolt' },
  { key: 'qbittorrent', label: 'Торенти', icon: 'pi-download' },
  { key: 'processes', label: 'Процеси', icon: 'pi-microchip' },
  { key: 'system', label: 'Система', icon: 'pi-desktop' }
]
</script>

<template>
  <nav
    class="fixed inset-x-0 bottom-0 z-50 border-t border-white/10 bg-panel pb-[env(safe-area-inset-bottom)]"
  >
    <ul class="mx-auto grid max-w-[920px] grid-cols-5 gap-2 px-3 py-3">
      <li v-for="item in items" :key="item.key">
        <button
          type="button"
          class="flex w-full flex-col items-center justify-center rounded-xl py-2.5 transition-colors"
          :class="
            active === item.key
              ? 'bg-primary/20 text-primary shadow-[0_0_16px_rgba(124,131,255,0.18)]'
              : 'text-white/60 hover:bg-white/10'
          "
          :aria-current="active === item.key ? 'page' : undefined"
          @click="active = item.key"
        >
          <i :class="['pi', item.icon, 'text-xl']"></i>
          <span class="text-[11px] leading-none sm:text-xs">{{ item.label }}</span>
        </button>
      </li>
    </ul>
  </nav>
</template>
