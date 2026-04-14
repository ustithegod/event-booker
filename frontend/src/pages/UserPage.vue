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
        <h2>User flow</h2>
        <p class="muted">
          Register, login, book events, confirm pending bookings, then watch expired pending bookings disappear after TTL.
        </p>
      </section>
    </div>

    <div class="stack">
      <EventTable
        title="Available events"
        :events="events"
        :bookable="true"
        :refreshable="true"
        @book="bookEvent"
        @refresh="loadEvents"
      />

      <BookingTable
        :bookings="bookings"
        @confirm="confirmBooking"
        @refresh="loadBookings"
      />
    </div>
  </div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import AuthPanel from '../components/AuthPanel.vue'
import BookingTable from '../components/BookingTable.vue'
import EventTable from '../components/EventTable.vue'
import { api } from '../api'
import { clearToken, getToken, setToken } from '../auth'

const token = ref(getToken())
const events = ref([])
const bookings = ref([])
const registerForm = reactive({ name: '', email: '', password: '' })
const loginForm = reactive({ email: '', password: '' })

let timerId = 0

onMounted(async () => {
  await loadEvents()
  if (token.value) {
    await loadBookings()
  }

  timerId = window.setInterval(async () => {
    await loadEvents()
    if (token.value) {
      await loadBookings()
    }
  }, 5000)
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
    await loadBookings()
  } catch (error) {
    alert(error.message)
  }
}

function logout() {
  token.value = ''
  clearToken()
  bookings.value = []
}

async function loadEvents() {
  try {
    const payload = await api.listEvents()
    events.value = payload.events || []
  } catch (error) {
    console.error(error)
  }
}

async function loadBookings() {
  if (!token.value) {
    bookings.value = []
    return
  }

  try {
    const payload = await api.getMyBookings(token.value)
    bookings.value = payload.bookings || []
  } catch (error) {
    alert(error.message)
  }
}

async function bookEvent(eventId) {
  if (!token.value) {
    alert('Login first')
    return
  }

  try {
    await api.bookEvent(token.value, eventId)
    await Promise.all([loadEvents(), loadBookings()])
  } catch (error) {
    alert(error.message)
  }
}

async function confirmBooking(bookingId) {
  if (!token.value) {
    alert('Login first')
    return
  }

  try {
    await api.confirmBooking(token.value, bookingId)
    await Promise.all([loadEvents(), loadBookings()])
  } catch (error) {
    alert(error.message)
  }
}
</script>
