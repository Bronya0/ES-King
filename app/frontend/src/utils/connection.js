import { computed, shallowRef } from 'vue'

// Set only after the backend has published the corresponding connection.
export const activeConnection = shallowRef(null)
export const activeConnectionId = computed(() => activeConnection.value?.id || '')
