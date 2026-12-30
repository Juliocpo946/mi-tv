<script setup>
import { computed } from 'vue'

const props = defineProps({ current: Object, programs: Array, now: Number })
defineEmits(['step', 'pause'])

const airing = computed(() =>
  props.programs.find(p => Date.parse(p.start) <= props.now && props.now < Date.parse(p.stop)))

const upcoming = computed(() => props.programs.filter(p => Date.parse(p.start) > props.now))

const progress = computed(() => {
  if (!airing.value) return 0
  const start = Date.parse(airing.value.start)
  return (props.now - start) / (Date.parse(airing.value.stop) - start)
})

const time = value => new Date(value).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })

const details = computed(() => [
  props.current.number && `Canal ${props.current.number}`,
  props.current.categories.join(', '),
  props.current.quality,
  props.current.source,
].filter(Boolean))
</script>

<template>
  <section class="panel">
    <template v-if="current">
      <div class="channel">
        <img v-if="current.logo" :src="current.logo" alt="" />
        <div>
          <h1>{{ current.name }}</h1>
          <ul class="details">
            <li v-for="d in details" :key="d">{{ d }}</li>
          </ul>
        </div>
      </div>

      <template v-if="airing">
        <h2>{{ airing.title }}</h2>
        <progress :value="progress" :aria-label="`Avance de ${airing.title}`" />
        <p class="times"><span>{{ time(airing.start) }}</span><span>{{ time(airing.stop) }}</span></p>
        <p v-if="airing.description">{{ airing.description }}</p>
      </template>
      <p v-else class="muted">Sin programación para esta hora.</p>
    </template>
    <p v-else class="muted">Elige un canal de la lista.</p>

    <nav>
      <button @click="$emit('step', 'prev')">Anterior</button>
      <button @click="$emit('pause')">Pausa / Reanudar</button>
      <button @click="$emit('step', 'next')">Siguiente</button>
    </nav>

    <details v-if="upcoming.length">
      <summary>Próximos programas ({{ upcoming.length }})</summary>
      <ol>
        <li v-for="p in upcoming" :key="p.start">
          <time>{{ time(p.start) }}</time>
          <span>{{ p.title }}</span>
        </li>
      </ol>
    </details>
  </section>
</template>

<style scoped>
.panel { background: var(--panel); border: 1px solid var(--line); border-radius: 12px; padding: 16px; }
.channel { display: flex; gap: 12px; align-items: center; }
img { width: 72px; height: 48px; object-fit: contain; }
h1 { font-size: 1.3rem; margin: 0; }
h2 { font-size: 1.1rem; margin: 16px 0 8px; }
p { margin: 8px 0; line-height: 1.45; }
ul, ol { list-style: none; margin: 0; padding: 0; }
.details { display: flex; flex-wrap: wrap; gap: 2px 12px; font-size: 0.85rem; color: var(--muted); }
.muted, .times { color: var(--muted); }
.times { display: flex; justify-content: space-between; font-size: 0.85rem; margin-top: 4px; }
progress { display: block; width: 100%; height: 6px; border: 0; background: var(--line); }
progress::-webkit-progress-bar { background: var(--line); }
progress::-webkit-progress-value { background: var(--progress); }
progress::-moz-progress-bar { background: var(--progress); }
nav { display: flex; gap: 8px; margin-top: 16px; }
nav button { flex: 1; }
summary { margin-top: 16px; cursor: pointer; }
ol { max-height: 40vh; overflow-y: auto; }
ol li { display: flex; gap: 12px; padding: 8px 0; border-bottom: 1px solid var(--line); }
time { color: var(--muted); font-variant-numeric: tabular-nums; white-space: nowrap; }
</style>