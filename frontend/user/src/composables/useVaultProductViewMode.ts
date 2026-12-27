import { ref } from 'vue'

export type VaultProductViewMode = 'grid' | 'list'

const STORAGE_KEY = 'vault-product-view-mode'

const readStoredViewMode = (): VaultProductViewMode => {
  if (typeof window === 'undefined') return 'grid'

  try {
    return window.localStorage.getItem(STORAGE_KEY) === 'list' ? 'list' : 'grid'
  } catch {
    return 'grid'
  }
}

// A module-level ref keeps Home and Products in sync during navigation; localStorage
// restores the visitor's choice after a reload.
const viewMode = ref<VaultProductViewMode>(readStoredViewMode())

const setViewMode = (mode: VaultProductViewMode) => {
  viewMode.value = mode
  try {
    window.localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // Keep the in-memory selection when browser storage is unavailable.
  }
}

export const useVaultProductViewMode = () => ({ viewMode, setViewMode })
