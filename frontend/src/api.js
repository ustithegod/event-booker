const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

export async function request(path, options = {}) {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    headers: {
      'Content-Type': 'application/json',
      ...(options.token ? { Authorization: `Bearer ${options.token}` } : {}),
      ...(options.headers || {})
    },
    method: options.method || 'GET',
    body: options.body ? JSON.stringify(options.body) : undefined
  })

  const contentType = response.headers.get('content-type') || ''
  const payload = contentType.includes('application/json') ? await response.json() : null

  if (!response.ok) {
    throw new Error(payload?.error || `request failed with status ${response.status}`)
  }

  return payload
}

export const api = {
  register(body) {
    return request('/users', { method: 'POST', body })
  },
  login(body) {
    return request('/auth/login', { method: 'POST', body })
  },
  listEvents() {
    return request('/events')
  },
  createEvent(token, body) {
    return request('/events', { method: 'POST', token, body })
  },
  bookEvent(token, eventId) {
    return request(`/events/${eventId}/book`, { method: 'POST', token, body: {} })
  },
  confirmBooking(token, bookingId) {
    return request(`/bookings/${bookingId}/confirm`, { method: 'POST', token, body: {} })
  },
  getMyBookings(token) {
    return request('/bookings/me', { token })
  }
}
