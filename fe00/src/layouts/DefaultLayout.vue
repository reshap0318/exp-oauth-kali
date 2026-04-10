<script setup lang="ts">
import TopBar from '@/components/layouts/TopBar.vue'
</script>

<template>
  <div class="min-h-screen bg-gray-100">
    <!-- Top Bar -->
    <TopBar />

    <!-- Page Content -->
    <main class="p-4">
      <router-view />
    </main>
  </div>
</template>

