<script setup lang="ts">
const appName = import.meta.env.VITE_APP_NAME || 'My App'
const authRedirectUrl = import.meta.env.VITE_AUTH_REDIRECT_URL
</script>

<template>
  <div>
    <h1 class="text-2xl font-bold text-gray-900 mb-6">Dashboard {{ appName }}</h1>
    
    <a
      v-if="authRedirectUrl"
      :href="authRedirectUrl"
      class="inline-flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
    >
      <span>Go to Auth Center</span>
    </a>
  </div>
</template>
