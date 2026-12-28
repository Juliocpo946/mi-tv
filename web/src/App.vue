<script setup>
import { ref, computed, onMounted } from 'vue'

const channels = ref([])
const search = ref('')
const current = ref(null)
const error = ref('')

const filtered = computed(() =>
  channels.value.filter(c =>
    c.name.toLowerCase().includes(search.value.toLowerCase())
  )
)

async function post(url) {
  const res = await fetch(url, { method: 'POST' })
  error.value = res.ok ? '' : 'No se pudo enviar la orden'
  return res.ok
}

async function play(c) {
  if (await post(`/api/play/${c.id}`)) current.value = c
}

async function step(direction) {
  const res = await fetch(`/api/${direction}`, { method: 'POST' })
  if (res.ok) current.value = await res.json()
  error.value = res.ok ? '' : 'No se pudo cambiar de canal'
}

onMounted(async () => {
  const res = await fetch('/api/channels')
  if (res.ok) channels.value = await res.json()
  else error.value = 'No se pudo cargar la lista'
})
</script>

<template>
  <main>
    <header>
      <p>{{ current ? 'Viendo: ' + current.name : 'Elige un canal' }}</p>
      <button @click="step('prev')">◀ Anterior</button>
<button @click="step('next')">Siguiente ▶</button>
      <button @click="post('/api/pause')">Pausa / Reanudar</button>
      <input v-model="search" placeholder="Buscar canal" />
      <p v-if="error">{{ error }}</p>
    </header>

    <button v-for="c in filtered" :key="c.id" class="channel" @click="play(c)">
      {{ c.name }}
    </button>
  </main>
</template>

<style scoped>
main { max-width: 480px; margin: auto; padding: 12px; }
header { position: sticky; top: 0; background: Canvas; padding: 8px 0; }
button, input { font-size: 1.1rem; padding: 12px; }
input, .channel { display: block; width: 100%; box-sizing: border-box; margin-top: 8px; }
.channel { text-align: left; }
</style>