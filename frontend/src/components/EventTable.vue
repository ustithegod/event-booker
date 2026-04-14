<template>
  <section class="panel">
    <div class="panel-header">
      <h2>{{ title }}</h2>
      <button v-if="refreshable" class="ghost-button" @click="$emit('refresh')">Refresh</button>
    </div>

    <div v-if="events.length === 0" class="empty-state">No events yet.</div>

    <table v-else class="table">
      <thead>
        <tr>
          <th>Title</th>
          <th>Date</th>
          <th>Total</th>
          <th>Free</th>
          <th>Current bookings</th>
          <th>TTL</th>
          <th v-if="bookable">Action</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="event in events" :key="event.id">
          <td>{{ event.title }}</td>
          <td>{{ formatDate(event.date) }}</td>
          <td>{{ event.total_seats }}</td>
          <td>{{ event.available_seats }}</td>
          <td>{{ event.total_seats - event.available_seats }}</td>
          <td>{{ event.booking_ttl }}</td>
          <td v-if="bookable">
            <button :disabled="event.available_seats < 1" @click="$emit('book', event.id)">Book</button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<script setup>
defineProps({
  title: { type: String, required: true },
  events: { type: Array, required: true },
  bookable: { type: Boolean, default: false },
  refreshable: { type: Boolean, default: false }
})

defineEmits(['book', 'refresh'])

function formatDate(value) {
  return new Date(value).toLocaleString()
}
</script>
