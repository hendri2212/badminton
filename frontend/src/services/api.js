const BASE_URL = process.env.VUE_APP_API_URL || '/api/v1'

async function request(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {})
  }

  const res = await fetch(`${BASE_URL}${path}`, {
    ...options,
    headers
  })

  const payload = await res.json().catch(() => ({}))
  if (!res.ok || payload.success === false) {
    throw new Error(payload.error || `Request gagal (${res.status})`)
  }
  return payload
}

export const api = {
  // Dashboard
  getDashboard() {
    return request('/dashboard')
  },

  // Members
  getMembers({ activeOnly = false, q = '' } = {}) {
    const params = new URLSearchParams()
    if (activeOnly) params.set('active_only', 'true')
    if (q) params.set('q', q)
    const qs = params.toString()
    return request(`/members${qs ? `?${qs}` : ''}`)
  },
  createMember(data) {
    return request('/members', { method: 'POST', body: JSON.stringify(data) })
  },
  updateMember(id, data) {
    return request(`/members/${id}`, { method: 'PUT', body: JSON.stringify(data) })
  },
  deleteMember(id) {
    return request(`/members/${id}`, { method: 'DELETE' })
  },
  settleMemberArrears(id) {
    return request(`/members/${id}/settle`, { method: 'POST' })
  },

  // Sessions
  getSessions() {
    return request('/sessions')
  },
  getSessionDetail(id) {
    return request(`/sessions/${id}`)
  },
  createSession(data) {
    return request('/sessions', { method: 'POST', body: JSON.stringify(data) })
  },
  updateSession(id, data) {
    return request(`/sessions/${id}`, { method: 'PUT', body: JSON.stringify(data) })
  },
  deleteSession(id) {
    return request(`/sessions/${id}`, { method: 'DELETE' })
  },
  recalculateSessionFees(id) {
    return request(`/sessions/${id}/recalculate`, { method: 'POST' })
  },

  // Attendances
  toggleAttendance(sessionId, memberId, isPresent) {
    return request(`/sessions/${sessionId}/attendances/toggle`, {
      method: 'POST',
      body: JSON.stringify({ member_id: memberId, is_present: isPresent })
    })
  },
  updateAttendance(attendanceId, data) {
    return request(`/attendances/${attendanceId}`, {
      method: 'PATCH',
      body: JSON.stringify(data)
    })
  }
}
