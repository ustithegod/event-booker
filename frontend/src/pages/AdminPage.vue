<template>
  <div class="page-grid">
    <div class="stack">
      <AuthPanel
        :register-form="registerForm"
        :login-form="loginForm"
        :token="token"
        @register="registerUser"
        @login="loginUser"
        @logout="logout"
      />

      <section class="panel">
        <h2>Create event</h2>
        <form class="stack" @submit.prevent="createEvent">
          <input v-model="form.title" placeholder="Event title" required />
          <input v-model="form.date" type="datetime-local" required />
          <input v-model.number="form.totalSeats" type="number" min="1" placeholder="Total seats" required />
          <input v-model="form.bookingTTL" placeholder="Booking TTL, e.g. 1m, 15m, 1h" required />
          <button :disabled="!token">Create event</button>
        </form>
        <p class="muted">This page is for quick admin testing. RBAC is not implemented yet.</p>
      </section>
    </div>

    <div class="stack">
      <EventTable
        title="Event status"
        :events="events"
        :refreshable="true"
        @refresh="loadEvents"
      />
    </div>
  </div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import AuthPanel from '../components/AuthPanel.vue'
import EventTable from '../components/EventTable.vue'
import { api } from '../api'
import { clearToken, getToken, setToken } from '../auth'

const token = ref(getToken())
const events = ref([])
const registerForm = reactive({ name: '', email: '', password: '' })
const loginForm = reactive({ email: '', password: '' })
const form = reactive({
  title: '',
  date: '',
  totalSeats: 10,
  bookingTTL: '1m'
})

let timerId = 0

onMounted(async () => {
  await loadEvents()
  timerId = window.setInterval(loadEvents, 5000)
})

onBeforeUnmount(() => {
  if (timerId) {
    window.clearInterval(timerId)
  }
})

async function registerUser() {
  try {
    await api.register(registerForm)
    alert('User created. Login to continue.')
    registerForm.name = ''
    registerForm.email = ''
    registerForm.password = ''
  } catch (error) {
    alert(error.message)
  }
}

async function loginUser() {
  try {
    const payload = await api.login(loginForm)
    token.value = payload.access_token
    setToken(payload.access_token)
  } catch (error) {
    alert(error.message)
  }
}

function logout() {
  token.value = ''
  clearToken()
}

async function loadEvents() {
  try {
    const payload = await api.listEvents()
    events.value = payload.events || []
  } catch (error) {
    console.error(error)
  }
}

async function createEvent() {
  if (!token.value) {
    alert('Login first')
    return
  }

  try {
    await api.createEvent(token.value, {
      title: form.title,
      date: new Date(form.date).toISOString(),
      total_seats: Number(form.totalSeats),
      booking_ttl: form.bookingTTL
    })
    form.title = ''
    form.date = ''
    form.totalSeats = 10
    form.bookingTTL = '1m'
    await loadEvents()
  } catch (error) {
    alert(error.message)
  }
}
</script>
