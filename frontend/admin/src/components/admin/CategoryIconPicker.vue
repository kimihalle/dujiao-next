<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Search, Check } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import MediaPicker from '@/components/admin/MediaPicker.vue'
import { categoryIcons, categoryIconPath, type CategoryIconGroup } from '@/utils/categoryIcons'

const props = defineProps<{ modelValue: string; inheritedIcon?: string }>()
const emit = defineEmits<{ 'update:modelValue': [value: string] }>()
const { t } = useI18n()
const open = ref(false)
const search = ref('')

const groups: CategoryIconGroup[] = ['social', 'media', 'gaming', 'shopping', 'lifestyle', 'tools', 'finance', 'mail']
const displayIcon = computed(() => props.modelValue || props.inheritedIcon || '')
const isInherited = computed(() => !props.modelValue && Boolean(props.inheritedIcon))
const filteredGroups = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  return groups.map((group) => ({
    group,
    icons: categoryIcons.filter((icon) => icon.group === group && (!query || `${icon.name} ${icon.slug}`.toLocaleLowerCase().includes(query))),
  })).filter((group) => group.icons.length > 0)
})

function selectIcon(icon: (typeof categoryIcons)[number]) {
  emit('update:modelValue', categoryIconPath(icon))
  open.value = false
}
</script>

<template>
  <div class="space-y-3">
    <Button type="button" variant="outline" class="w-full justify-start gap-3 sm:w-auto" @click="open = true">
      <span class="grid h-8 w-8 shrink-0 place-items-center rounded-lg border border-border bg-white">
        <img v-if="displayIcon" :src="displayIcon" alt="" class="h-5 w-5 object-contain" />
        <Search v-else class="h-4 w-4 text-muted-foreground" />
      </span>
      <span>{{ isInherited ? t('admin.categoryIcons.inherited') : t('admin.categoryIcons.open', { count: categoryIcons.length }) }}</span>
    </Button>

    <MediaPicker :model-value="props.modelValue" scene="category" @update:model-value="emit('update:modelValue', String($event || ''))" />

    <Dialog v-model:open="open">
      <DialogScrollContent class="my-4 max-h-[calc(100vh-2rem)] w-[calc(100vw-1.5rem)] max-w-5xl gap-4 overflow-y-auto p-4 sm:my-8 sm:w-[calc(100vw-3rem)] sm:p-6">
        <DialogHeader>
          <DialogTitle>{{ t('admin.categoryIcons.title') }}</DialogTitle>
          <p class="text-sm text-muted-foreground">{{ t('admin.categoryIcons.description') }}</p>
        </DialogHeader>

        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input v-model="search" class="pl-9" :placeholder="t('admin.categoryIcons.search')" />
        </div>

        <div v-if="filteredGroups.length" class="space-y-5">
          <section v-for="group in filteredGroups" :key="group.group" :aria-label="t(`admin.categoryIcons.groups.${group.group}`)">
            <h3 class="mb-2 text-sm font-semibold text-foreground">{{ t(`admin.categoryIcons.groups.${group.group}`) }}</h3>
            <div class="grid grid-cols-3 gap-2 sm:grid-cols-4 md:grid-cols-6 lg:grid-cols-8">
              <button
                v-for="icon in group.icons"
                :key="icon.slug"
                type="button"
                class="relative flex h-[92px] min-w-0 flex-col items-center justify-center gap-1.5 rounded-xl border-2 bg-white px-2 text-center text-foreground transition hover:border-primary/50 hover:shadow-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                :class="props.modelValue === categoryIconPath(icon) ? 'border-primary shadow-sm' : 'border-transparent'"
                :aria-label="icon.name"
                :aria-pressed="props.modelValue === categoryIconPath(icon)"
                @click="selectIcon(icon)"
              >
                <img :src="categoryIconPath(icon)" :alt="icon.name" class="h-10 w-10 shrink-0 object-contain" loading="lazy" />
                <span class="w-full truncate text-[11px] leading-tight">{{ icon.name }}</span>
                <Check v-if="props.modelValue === categoryIconPath(icon)" class="absolute right-1 top-1 h-4 w-4 rounded-full bg-primary p-0.5 text-primary-foreground" />
              </button>
            </div>
          </section>
        </div>
        <p v-else class="py-12 text-center text-sm text-muted-foreground">{{ t('admin.categoryIcons.empty') }}</p>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
