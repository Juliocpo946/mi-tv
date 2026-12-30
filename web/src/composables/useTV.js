import { ref, computed, watch, onMounted, onUnmounted } from 'vue'

const API = '/api'
const REFRESH_MS = 30_000
const KEY_REFRESH_MS = 3_000

export function useTV() {
  const channels = ref([])
  const favorites = ref([])
  const current = ref(null)
  const programs = ref([])
  const now = ref(Date.now())
  const search = ref('')
  const filter = ref('all')
  const error = ref('')
  let timer
  let keyTimer

  const isFav = c => favorites.value.includes(c.id)

  const categories = computed(() =>
    [...new Set(channels.value.flatMap(c => c.categories))].sort())

  const visible = computed(() => {
    const text = search.value.trim().toLowerCase()
    return channels.value.filter(c => {
      const matchesText =
        c.name.toLowerCase().includes(text) || String(c.number).startsWith(text)
      const matchesFilter =
        filter.value === 'all' ||
        (filter.value === 'favorites' ? isFav(c) : c.categories.includes(filter.value))
      return matchesText && matchesFilter
    })
  })

  async function request(path, method = 'GET') {
    try {
      const res = await fetch(API + path, { method })
      if (!res.ok) throw new Error((await res.text()) || res.statusText)
      error.value = ''
      return res
    } catch (e) {
      error.value = e.message
      return null
    }
  }

  async function load(path, target) {
    const res = await request(path)
    if (res) target.value = await res.json()
  }

  async function loadPrograms() {
    const id = current.value?.id
    if (!id) return
    const res = await request(`/guide/${id}`)
    if (!res) return
    const list = await res.json()
    // Ignora la respuesta si el canal cambió mientras llegaba.
    if (id === current.value?.id) programs.value = list
  }

  async function refresh() {
    now.value = Date.now()
    await load('/current', current)
    await load('/favorites', favorites)
    await loadPrograms()
  }

  async function play(c) {
    const res = await request(`/play/${c.id}`, 'POST')
    if (res) {
      current.value = await res.json()
    } else if (error.value.includes('canal no disponible')) {
      channels.value = channels.value.filter(x => x.id !== c.id)
    }
  }

  async function step(direction) {
    const res = await request(`/${direction}`, 'POST')
    if (res) current.value = await res.json()
  }

  const pause = () => request('/pause', 'POST')

  async function press(key) {
    await request(`/key/${key}`, 'POST')
    // El botón pudo cambiar de canal en la tele.
    clearTimeout(keyTimer)
    keyTimer = setTimeout(refresh, KEY_REFRESH_MS)
  }

  async function toggle(c) {
    const wasFav = isFav(c)
    if (!(await request(`/favorites/${c.id}`, wasFav ? 'DELETE' : 'PUT'))) return
    favorites.value = wasFav
      ? favorites.value.filter(id => id !== c.id)
      : [...favorites.value, c.id]
  }

  watch(() => current.value?.id, () => {
    programs.value = []
    now.value = Date.now()
    loadPrograms()
  })

  onMounted(async () => {
    await load('/channels', channels)
    await refresh()
    timer = setInterval(refresh, REFRESH_MS)
  })

  onUnmounted(() => {
    clearInterval(timer)
    clearTimeout(keyTimer)
  })

  return {
    current, programs, now, search, filter, categories, error, visible,
    isFav, play, step, pause, press, toggle,
  }
}