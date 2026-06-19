import http from '@/api/http'

/** Абсолютные ссылки с BASE_URL (localhost:8080) → путь через прокси Vite (/api/...). */
export function toApiPath(url) {
  if (!url) return url
  if (url.startsWith('/api/')) return url
  try {
    const u = new URL(url, window.location.origin)
    if (u.pathname.startsWith('/api/')) return u.pathname + u.search
  } catch {
    /* ignore */
  }
  return url
}

function filenameFromDisposition(header) {
  if (!header) return null
  const star = /filename\*=UTF-8''([^;]+)/i.exec(header)
  if (star) {
    try {
      return decodeURIComponent(star[1])
    } catch {
      return star[1]
    }
  }
  const plain = /filename="([^"]+)"/i.exec(header)
  return plain ? plain[1] : null
}

async function parseBlobError(err) {
  const res = err?.response
  if (!res?.data || !(res.data instanceof Blob)) {
    return err
  }
  const ct = (res.headers?.['content-type'] || '').toLowerCase()
  if (!ct.includes('json') && res.data.type && !res.data.type.includes('json')) {
    return err
  }
  try {
    const text = await res.data.text()
    const j = JSON.parse(text)
    const e = new Error(j.error || j.message || 'download_failed')
    e.httpStatus = res.status
    return e
  } catch {
    const e = new Error('download_failed')
    e.httpStatus = res.status
    return e
  }
}

/** Сообщение для UI при ошибке скачивания. */
export function downloadErrorMessage(err) {
  const status = err?.httpStatus ?? err?.response?.status
  const code = err?.message
  if (status === 404 || code === 'not_found' || code === 'file_not_found') {
    return 'Файл не найден на сервере. Сформируйте документ заново.'
  }
  if (status === 403 || code === 'forbidden') {
    return 'Нет доступа к файлу'
  }
  if (code === 'empty_file') {
    return 'Сервер вернул пустой файл'
  }
  return 'Не удалось скачать файл'
}

/** Скачивание защищённых файлов/PDF с cookie-сессией (не открывать :8080 в новой вкладке). */
export async function downloadAuthenticated(urlOrPath, fallbackName = 'download') {
  const path = toApiPath(urlOrPath)
  if (!path) {
    const e = new Error('empty_url')
    throw e
  }
  let res
  try {
    res = await http.get(path, { responseType: 'blob' })
  } catch (err) {
    throw await parseBlobError(err)
  }
  if (res.status < 200 || res.status >= 300) {
    const e = new Error('download_failed')
    e.httpStatus = res.status
    throw e
  }
  let blob = res.data
  if (!(blob instanceof Blob) || blob.size === 0) {
    const e = new Error('empty_file')
    e.httpStatus = res.status
    throw e
  }
  const ct = (res.headers['content-type'] || blob.type || '').toLowerCase()
  if (ct.includes('application/json')) {
    try {
      const text = await blob.text()
      const j = JSON.parse(text)
      const e = new Error(j.error || j.message || 'download_failed')
      e.httpStatus = res.status
      throw e
    } catch (e) {
      if (e instanceof Error && e.message !== 'download_failed' && !e.httpStatus) throw e
      const err = new Error('download_failed')
      err.httpStatus = res.status
      throw err
    }
  }
  const name = filenameFromDisposition(res.headers['content-disposition']) || fallbackName
  const type = res.headers['content-type'] || blob.type || 'application/octet-stream'
  const href = URL.createObjectURL(blob instanceof Blob && blob.type ? blob : new Blob([blob], { type }))
  try {
    const a = document.createElement('a')
    a.href = href
    a.download = name
    a.rel = 'noopener'
    document.body.appendChild(a)
    a.click()
    a.remove()
  } finally {
    URL.revokeObjectURL(href)
  }
  return name
}
