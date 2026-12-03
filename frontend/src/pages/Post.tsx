import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { ApiError, fetchJSON, isAbortError, PostFull } from '../api'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

type State =
  | { status: 'loading' }
  | { status: 'ready'; post: PostFull }
  | { status: 'not-found' }
  | { status: 'error' }

function Post() {
  const { slug } = useParams<{ slug: string }>()
  const [state, setState] = useState<State>({ status: 'loading' })

  useEffect(() => {
    const controller = new AbortController()
    setState({ status: 'loading' })

    fetchJSON<PostFull>(`/api/posts/${encodeURIComponent(slug ?? '')}`, controller.signal)
      .then(post => setState({ status: 'ready', post }))
      .catch(err => {
        if (isAbortError(err)) return
        console.error(err)
        // 400 — невалидный slug, для читателя это тоже «не найдено»
        const notFound = err instanceof ApiError && (err.status === 404 || err.status === 400)
        setState({ status: notFound ? 'not-found' : 'error' })
      })

    return () => controller.abort()
  }, [slug])

  const title =
    state.status === 'ready' ? state.post.title
    : state.status === 'not-found' ? 'Post not found'
    : undefined
  useDocumentTitle(title)

  if (state.status === 'loading') {
    return <div className="loading">Loading...</div>
  }

  if (state.status === 'not-found') {
    return (
      <div className="not-found">
        <h1>Post not found</h1>
        <Link to="/">← Back to home</Link>
      </div>
    )
  }

  if (state.status === 'error') {
    return (
      <div className="error">
        <h1>Something went wrong</h1>
        <p>The post could not be loaded. Please try again later.</p>
        <Link to="/">← Back to home</Link>
      </div>
    )
  }

  const { post } = state
  return (
    <article className="post">
      <header>
        <h1>{post.title}</h1>
        <div className="post-meta">
          <span className="date">{post.date}</span>
          <span className="category">{post.category}</span>
          {post.tags?.map(tag => (
            <span className="tag" key={tag}>{tag}</span>
          ))}
        </div>
      </header>
      <div
        className="post-content"
        dangerouslySetInnerHTML={{ __html: post.content }}
      />
      <Link to="/" className="back-link">← Back to all posts</Link>
    </article>
  )
}

export default Post
