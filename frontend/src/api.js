const root = '/api/owner'

export class ApiError extends Error {
  constructor(status, fields) {
    super(`HTTP ${status}`)
    this.status = status
    this.fields = fields
  }
}

async function request(path, method = 'GET', body) {
  const options = { method, credentials: 'same-origin', cache: 'no-store' }
  if (body !== undefined) {
    options.headers = { 'Content-Type': 'application/json' }
    options.body = JSON.stringify(body)
  }
  const response = await fetch(root + path, options)
  if (!response.ok) {
    const error = await response.json().catch(() => ({}))
    throw new ApiError(response.status, error?.fields)
  }
  if (path === '/session' || response.status === 204) return
  return response.json()
}

export const owner = {
  login: password => request('/session', 'POST', { password }),
  logout: () => request('/session', 'DELETE'),
  list: () => request('/articles'),
  detail: id => request(`/articles/${id}`),
  remove: id => request(`/articles/${id}`, 'DELETE'),
  save(id, fields) {
    return id == null
      ? request('/articles', 'POST', fields)
      : request(`/articles/${id}`, 'PUT', fields)
  },
}
