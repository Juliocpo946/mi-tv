import { ref, computed, onMounted } from 'vue'

export function useTV() {
  const channels = ref([])
  const favorites = ref([])
  const current = ref(null)
  const search = ref('')
  const error = ref('')
  const category = ref('')

  const categories = computed(() => [...new Set(channels.value.map(c => c.category))])
  const isFav = c => favorites.value.includes(c.id)

  const visible = computed(() => {
    const text = search.value.toLowerCase()
    return channels.value
      .filter(c => !category.value || c.category === category.value)
      .filter(c => c.name.toLowerCase().includes(text))
      .sort((a, b) => isFav(b) - isFav(a))
      .slice(0, 100)
  })

  async function request(url, method = 'GET') {
    try {
      const res = await fetch(url, { method })
      if (!res.ok) throw new Error((await res.text()) || res.statusText)
      error.value = ''
      return res
    } catch (e) {
      error.value = e.message
      return null
    }
  }

  async function play(c) {
    const res = await request(`/api/play/${c.id}`, 'POST')
    if (res) {
      current.value = await res.json()
    } else if (error.value.includes('canal no disponible')) {
      channels.value = channels.value.filter(x => x.id !== c.id)
    }
  }

  async function step(direction) {
    const res = await request(`/api/${direction}`, 'POST')
    if (res) current.value = await res.json()
  }

  const pause = () => request('/api/pause', 'POST')

  async function toggle(c) {
    const wasFav = isFav(c)
    if (!(await request(`/api/favorites/${c.id}`, wasFav ? 'DELETE' : 'PUT'))) return
    favorites.value = wasFav
      ? favorites.value.filter(id => id !== c.id)
      : [...favorites.value, c.id]
  }

  onMounted(async () => {
    const load = async (url, target) => {
      const res = await request(url)
      if (res) target.value = await res.json()
    }
    await load('/api/channels', channels)
    await load('/api/favorites', favorites)
    await load('/api/current', current)
  })

  return {
    current, search, error, category, categories,
    visible, isFav, play, step, pause, toggle,
  }
}