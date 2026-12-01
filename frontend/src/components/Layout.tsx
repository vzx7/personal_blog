import { Link, Outlet } from 'react-router-dom'
import { CATEGORIES } from '../categories'

function Layout() {
  return (
    <div className="container">
      <header>
        <nav>
          <Link to="/" className="logo">My Blog</Link>
          <ul className="nav-links">
            <li><Link to="/">Home</Link></li>
            <li className="dropdown">
              <span>Categories</span>
              <ul className="dropdown-menu">
                {CATEGORIES.map(c => (
                  <li key={c.name}>
                    <Link to={`/?category=${encodeURIComponent(c.name)}`}>{c.name}</Link>
                  </li>
                ))}
              </ul>
            </li>
            <li><Link to="/about">About</Link></li>
          </ul>
        </nav>
      </header>
      <main>
        <Outlet />
      </main>
      <footer>
        <p>&copy; {new Date().getFullYear()} My Blog</p>
      </footer>
    </div>
  )
}

export default Layout
