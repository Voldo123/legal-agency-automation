import axios from 'axios'

const http = axios.create({
  baseURL: '',
  withCredentials: true,
  headers: { 'Content-Type': 'application/json' },
})

http.interceptors.request.use((config) => {
  if (config.data instanceof FormData) {
    delete config.headers['Content-Type']
  }
  return config
})

http.interceptors.response.use(
  (r) => r,
  async (err) => {
    const p = window.location.pathname
    if (err.response?.status === 401 && !p.startsWith('/login') && !p.startsWith('/register')) {
      const back = encodeURIComponent(p + window.location.search)
      window.location.assign(`/login?redirect=${back}`)
      return Promise.reject(err)
    }
    return Promise.reject(err)
  }
)

export default http
