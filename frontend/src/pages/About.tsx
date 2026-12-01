import { CATEGORIES } from '../categories'
import { useDocumentTitle } from '../hooks/useDocumentTitle'

function About() {
  useDocumentTitle('About')

  return (
    <article className="about">
      <h1>About</h1>
      <p>
        Welcome to my personal blog. This is a space where I share thoughts on
        various topics including personal experiences, religion, and software
        development.
      </p>
      <p>
        The blog is built with a minimalist design, focusing on readability and
        clean typography. Posts are organized into three categories:
      </p>
      <ul>
        {CATEGORIES.map(c => (
          <li key={c.name}><strong>{c.name}</strong> - {c.description}</li>
        ))}
      </ul>
      <p>
        New posts are added manually. Feel free to explore and come back anytime.
      </p>
    </article>
  )
}

export default About
