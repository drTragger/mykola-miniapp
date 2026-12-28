<script setup>
defineProps({ unread: { type: Number, default: 0 } })
defineEmits(['open-notifications'])
</script>

<template>
  <header class="flex items-center justify-between">
    <div>
      <div class="text-sm font-bold uppercase tracking-wider text-white/60">Mykola Hub</div>
      <div class="mt-1 text-sm leading-snug text-white/60">Панель моніторингу Raspberry Pi</div>
    </div>

    <button
      type="button"
      class="relative h-11 w-11 rounded-xl border border-white/10 bg-white/5 text-white/80"
      :aria-label="unread ? `Сповіщення, нових: ${unread}` : 'Сповіщення'"
      @click="$emit('open-notifications')"
    >
      <i class="pi pi-bell text-lg"></i>
      <span
        v-if="unread"
        class="absolute -right-1 -top-1 h-5 min-w-5 rounded-full bg-orange px-1 text-center text-xs font-bold leading-5 text-background"
        >{{ unread > 99 ? '99+' : unread }}</span
      >
    </button>
  </header>
</template>
