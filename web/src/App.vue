<script setup>
import PlayerControls from './components/PlayerControls.vue'
import ChannelList from './components/ChannelList.vue'
import { useTV } from './composables/useTV'

const { current, programs, now, search, error, visible, isFav, play, step, pause, toggle } = useTV()
</script>

<template>
  <main>
    <PlayerControls :current="current" :programs="programs" :now="now" @step="step" @pause="pause" />

    <header>
      <input v-model="search" placeholder="Buscar canal" aria-label="Buscar canal" />
      <p v-if="error" role="alert">{{ error }}</p>
    </header>

    <ChannelList :channels="visible" :is-fav="isFav" @play="play" @toggle="toggle" />
  </main>
</template>

<style scoped>
main { max-width: 480px; margin: auto; padding: 12px; }
header { position: sticky; top: 0; background: var(--bg); padding: 8px 0; }
input { width: 100%; box-sizing: border-box; }
</style>