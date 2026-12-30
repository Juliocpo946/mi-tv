<script setup>
import { computed } from 'vue'

const props = defineProps({ current: Object, programs: Array, now: Number })

const airing = computed(() =>
  props.programs.find(p => Date.parse(p.start) <= props.now && props.now < Date.parse(p.stop)))

const next = computed(() => props.programs.find(p => Date.parse(p.start) > props.now))

const time = value => new Date(value).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
</script>

<template>
  <section class="now">
    <template v-if="current">
      <div class="title">
        <img
          v-if="current.logo"
          :key="current.logo"
          :src="current.logo"
          alt=""
          @error="$event.target.hidden = true"
        />
        <h1>{{ current.number || '—' }} · {{ current.name }}</h1>
      </div>
      <p v-if="airing">Ahora: {{ airing.title }} (hasta {{ time(airing.stop) }})</p>
      <p v-else>Sin programación para esta hora.</p>
      <p v-if="next" class="muted">Sigue {{ time(next.start) }}: {{ next.title }}</p>

      <details v-if="airing || next">
        <summary>Ver descripción completa</summary>
        <template v-if="airing">
          <h2>Ahora: {{ airing.title }}</h2>
          <p class="description">{{ airing.description || 'La guía no trae descripción.' }}</p>
        </template>
        <template v-if="next">
          <h2>Sigue: {{ next.title }}</h2>
          <p class="description">{{ next.description || 'La guía no trae descripción.' }}</p>
        </template>
      </details>
    </template>
    <p v-else class="muted">Elige un canal de la lista.</p>
  </section>
</template>

<style scoped>
.now { padding: 12px 4px; overflow-wrap: anywhere; }
.title { display: flex; align-items: center; gap: 12px; }
.title img { flex: 0 0 72px; width: 72px; height: 48px; object-fit: contain; }
h1 { min-width: 0; font-size: 1.2rem; margin: 0; }
h2 { font-size: 1rem; margin: 12px 0 4px; }
p { margin: 6px 0; }
summary { cursor: pointer; padding: 10px 0; }
.description { line-height: 1.45; white-space: pre-line; }
.muted { color: var(--muted); }
</style>