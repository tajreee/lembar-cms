const root = '/api/owner'

export class ApiError extends Error {
  constructor(status, fields, detail) {
    super(`HTTP ${status}`)
    this.status = status
    this.fields = fields
    this.detail = detail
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
    throw new ApiError(response.status, error?.fields, error?.error)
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
  tokens: () => request('/tokens'),
  addToken: name => request('/tokens', 'POST', { name }),
  removeToken: id => request(`/tokens/${id}`, 'DELETE'),
  save(id, fields) {
    return id == null
      ? request('/articles', 'POST', fields)
      : request(`/articles/${id}`, 'PUT', fields)
  },
}
