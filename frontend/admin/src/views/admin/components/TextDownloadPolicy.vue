<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

const blocked = defineModel<boolean>({ required: true })
defineProps<{ disabled?: boolean }>()
const { t } = useI18n()
const id = useId()
</script>

<template>
  <div class="space-y-2">
    <div :id="id" class="text-xs font-medium text-muted-foreground">{{ t('admin.products.form.textDownload') }}</div>
    <RadioGroup
      :model-value="blocked ? 'inline' : 'download'"
      :aria-labelledby="id"
      :aria-describedby="`${id}-hint`"
      :disabled="disabled"
      class="flex flex-wrap gap-2"
      @update:model-value="blocked = $event !== 'download'"
    >
      <label v-for="mode in ['inline', 'download']" :key="mode"
        class="flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-xs font-medium transition-colors has-[[data-state=checked]]:border-primary/50 has-[[data-state=checked]]:bg-primary/5 has-[[data-state=checked]]:text-primary">
        <RadioGroupItem :value="mode" />
        {{ t(mode === 'inline' ? 'admin.products.form.textInline' : 'admin.products.form.textDownloadAllowed') }}
      </label>
    </RadioGroup>
    <p :id="`${id}-hint`" class="text-xs text-muted-foreground">{{ t('admin.products.form.textDownloadHint') }}</p>
  </div>
</template>
