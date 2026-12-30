<script setup>
defineProps({ channels: Array, isFav: Function, currentId: String })
defineEmits(['play', 'toggle'])
</script>

<template>
  <p v-if="!channels.length">No hay canales con ese filtro.</p>

  <div v-for="c in channels" :key="c.id" class="row">
    <button
      class="channel"
      :class="{ active: c.id === currentId }"
      :aria-current="c.id === currentId"
      @click="$emit('play', c)"
    >
      <span class="logo">
        <img v-if="c.logo" :src="c.logo" alt="" loading="lazy" @error="$event.target.hidden = true" />
      </span>
      <span class="text">
        {{ c.number || '—' }} · {{ c.name }}
        <small>{{ c.categories[0] || 'Sin categoría' }}</small>
      </span>
    </button>
    <button :aria-label="isFav(c) ? 'Quitar favorito' : 'Marcar favorito'" @click="$emit('toggle', c)">
      {{ isFav(c) ? '★' : '☆' }}
    </button>
  </div>
</template>

<style scoped>
.row { display: flex; gap: 8px; margin-top: 8px; }
button { font-size: 1.1rem; padding: 12px; }
.channel { flex: 1; min-width: 0; display: flex; align-items: center; gap: 12px; text-align: left; }
.logo { flex: 0 0 56px; height: 40px; }
.logo img { width: 100%; height: 100%; object-fit: contain; }
.text { min-width: 0; overflow-wrap: anywhere; }
.active { border-color: var(--progress); border-width: 3px; }
small { display: block; font-size: 0.8rem; opacity: 0.7; }
</style>