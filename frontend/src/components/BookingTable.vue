<template>
  <section class="panel">
    <div class="panel-header">
      <h2>My bookings</h2>
      <button class="ghost-button" @click="$emit('refresh')">Refresh</button>
    </div>

    <div v-if="bookings.length === 0" class="empty-state">No bookings yet.</div>

    <table v-else class="table">
      <thead>
        <tr>
          <th>Booking ID</th>
          <th>Event ID</th>
          <th>Status</th>
          <th>Expires</th>
          <th>Action</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="booking in bookings" :key="booking.id">
          <td class="mono">{{ shortId(booking.id) }}</td>
          <td class="mono">{{ shortId(booking.event_id) }}</td>
          <td>
            <span :class="['badge', `badge-${booking.status}`]">{{ booking.status }}</span>
          </td>
          <td>{{ formatDate(booking.expires_at) }}</td>
          <td>
            <button
              :disabled="booking.status !== 'pending'"
              @click="$emit('confirm', booking.id)"
            >
              Confirm
            </button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<script setup>
defineProps({
  bookings: { type: Array, required: true }
})

defineEmits(['confirm', 'refresh'])

function formatDate(value) {
  return new Date(value).toLocaleString()
}

function shortId(value) {
  return `${value.slice(0, 8)}...`
}
</script>
