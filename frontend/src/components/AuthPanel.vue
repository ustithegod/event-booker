<template>
  <section class="panel">
    <div class="panel-header">
      <h2>Auth</h2>
      <button v-if="token" class="ghost-button" @click="$emit('logout')">Logout</button>
    </div>

    <p v-if="token" class="ok-text">Authenticated. Bearer token stored in browser.</p>

    <div class="grid two" v-else>
      <form class="stack" @submit.prevent="$emit('register')">
        <h3>Register</h3>
        <input v-model="registerForm.name" placeholder="Name" required />
        <input v-model="registerForm.email" type="email" placeholder="Email" required />
        <input v-model="registerForm.password" type="password" placeholder="Password" required />
        <button>Create user</button>
      </form>

      <form class="stack" @submit.prevent="$emit('login')">
        <h3>Login</h3>
        <input v-model="loginForm.email" type="email" placeholder="Email" required />
        <input v-model="loginForm.password" type="password" placeholder="Password" required />
        <button>Get token</button>
      </form>
    </div>
  </section>
</template>

<script setup>
defineProps({
  registerForm: { type: Object, required: true },
  loginForm: { type: Object, required: true },
  token: { type: String, required: true }
})

defineEmits(['register', 'login', 'logout'])
</script>
