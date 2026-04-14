<template>
  <div class="shell">
    <header class="topbar">
      <div>
        <p class="eyebrow">Event Booker</p>
        <h1>Booking dashboard</h1>
      </div>
      <nav class="nav">
        <RouterLink to="/user">User</RouterLink>
        <RouterLink to="/admin">Admin</RouterLink>
      </nav>
    </header>

    <main>
      <RouterView />
    </main>
  </div>
</template>

<script setup>
import { RouterLink, RouterView } from 'vue-router'
</script>
