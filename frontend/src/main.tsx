import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App'
// chroma.css идёт первым: main.css переопределяет фон блоков кода под тему сайта.
import './styles/chroma.css'
import './styles/main.css'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>,
)
