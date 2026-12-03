import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { fetchJSON, isAbortError, PostMeta } from '../api'
import { isKnownCategory } from '../categories'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

type State =
  | { status: 'loading' }
  | { status: 'ready'; posts: PostMeta[] }
  | { status: 'error' }

function Home() {
  const [state, setState] = useState<State>({ status: 'loading' })
  const [searchParams] = useSearchParams()
  const category = searchParams.get('category')

  useDocumentTitle(category ?? undefined)

  useEffect(() => {
    const controller = new AbortController()

    fetchJSON<PostMeta[]>('/api/posts', controller.signal)
      .then(posts => setState({ status: 'ready', posts }))
      .catch(err => {
        if (isAbortError(err)) return
        console.error(err)
        setState({ status: 'error' })
      })

    return () => controller.abort()
  }, [])

  if (state.status === 'loading') {
    return <div className="loading">Loading...</div>
  }

  if (state.status === 'error') {
    return (
      <div className="error">
        <h1>Something went wrong</h1>
        <p>Posts could not be loaded. Please try again later.</p>
      </div>
    )
  }

  if (category && !isKnownCategory(category)) {
    return (
      <div className="not-found">
        <h1>Unknown category</h1>
        <p>There is no category “{category}”.</p>
        <Link to="/">← Back to all posts</Link>
      </div>
    )
  }

  const filteredPosts = category
    ? state.posts.filter(post => post.category === category)
    : state.posts

  return (
    <div className="home">
      <h1>{category ? `${category} Posts` : 'All Posts'}</h1>
      {filteredPosts.length === 0 ? (
        <p>No posts found.</p>
      ) : (
        <ul className="post-list">
          {filteredPosts.map(post => (
            <li key={post.slug} className="post-item">
              <Link to={`/post/${post.slug}`}>
                <h2>{post.title}</h2>
              </Link>
              {post.excerpt && <p className="post-excerpt">{post.excerpt}</p>}
              <div className="post-meta">
                <span className="date">{post.date}</span>
                <span className="category">{post.category}</span>
              </div>
            </li>
          ))}
        </ul>
      )}
      {category && (
        <Link to="/" className="back-link">← Back to all posts</Link>
      )}
    </div>
  )
}

export default Home
