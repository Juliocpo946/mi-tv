<script setup>
defineProps({ channels: Array, isFav: Function })
defineEmits(['play', 'toggle'])
</script>

<template>
  <div v-for="c in channels" :key="c.id" class="row">
    <button class="channel" @click="$emit('play', c)">
      {{ c.number || '—' }} · {{ c.name }}
      <small>{{ c.categories[0] || 'Sin categoría' }}</small>
    </button>
    <button :aria-label="isFav(c) ? 'Quitar favorito' : 'Marcar favorito'" @click="$emit('toggle', c)">
      {{ isFav(c) ? '★' : '☆' }}
    </button>
  </div>
</template>

<style scoped>
.row { display: flex; gap: 8px; margin-top: 8px; }
button { font-size: 1.1rem; padding: 12px; }
.channel { flex: 1; text-align: left; }
small { display: block; font-size: 0.8rem; opacity: 0.7; }
</style>