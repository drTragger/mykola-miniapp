<script setup>
import Button from 'primevue/button'
import Checkbox from 'primevue/checkbox'
import Dialog from 'primevue/dialog'
import { ref, watch } from 'vue'

// The torrents to delete; the dialog is open while there are any.
const torrents = defineModel({ type: Array, required: true })
defineProps({ busy: { type: Boolean, default: false }, error: { type: String, default: '' } })
defineEmits(['confirm'])

const withFiles = ref(false)
watch(torrents, () => (withFiles.value = false))
</script>

<template>
  <Dialog
    :visible="torrents.length > 0"
    modal
    header="Видалення торентів"
    class="mx-4 w-[28rem] max-w-[calc(100vw-2rem)]"
    @update:visible="torrents = []"
  >
    <div class="space-y-4">
      <p class="text-sm text-white/70 [overflow-wrap:anywhere]">
        {{
          torrents.length === 1 ? `Видалити «${torrents[0].name}»?` : `Видалити торенти: ${torrents.length}?`
        }}
      </p>
      <div class="flex items-center gap-2">
        <Checkbox v-model="withFiles" binary input-id="delete-files" />
        <label for="delete-files" class="text-sm text-white/80">Також видалити завантажені файли</label>
      </div>
      <div v-if="error" role="alert" class="text-sm text-red-300">{{ error }}</div>
      <div class="flex justify-end gap-2">
        <Button label="Скасувати" text @click="torrents = []" />
        <Button
          label="Видалити"
          icon="pi pi-trash"
          severity="danger"
          :loading="busy"
          @click="$emit('confirm', withFiles)"
        />
      </div>
    </div>
  </Dialog>
</template>
