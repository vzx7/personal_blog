export interface PostMeta {
  slug: string
  title: string
  date: string
  category: string
  // Бэкенд отдаёт их только заполненными (omitempty), поэтому опциональны.
  excerpt?: string
  tags?: string[]
}

export interface PostFull extends PostMeta {
  content: string
}

export class ApiError extends Error {
  constructor(public status: number) {
    super(`Request failed with status ${status}`)
  }
}

// fetchJSON бросает ApiError для не-2xx ответов, чтобы 404 можно было
// отличить от сетевой или серверной ошибки.
export async function fetchJSON<T>(url: string, signal?: AbortSignal): Promise<T> {
  const res = await fetch(url, { signal })
  if (!res.ok) {
    throw new ApiError(res.status)
  }
  return res.json() as Promise<T>
}

export function isAbortError(err: unknown): boolean {
  return err instanceof DOMException && err.name === 'AbortError'
}
