import { Component } from 'react'
import { Link } from 'react-router-dom'

export class ErrorBoundary extends Component {
  state = { hasError: false }

  static getDerivedStateFromError() {
    return { hasError: true }
  }

  componentDidCatch(error) {
    console.error(error)
  }

  reset = () => {
    this.setState({ hasError: false })
  }

  render() {
    if (!this.state.hasError) return this.props.children

    return (
      <div className="page-center error-fallback">
        <div className="status-mark">!</div>
        <h1>Раздел не открылся</h1>
        <p className="muted">Интерфейс поймал ошибку и не дал приложению зависнуть. Попробуйте открыть раздел еще раз.</p>
        <div className="row-actions">
          <button type="button" className="btn btn-primary" onClick={this.reset}>Повторить</button>
          <Link to="/" className="btn btn-secondary" onClick={this.reset}>На главную</Link>
        </div>
      </div>
    )
  }
}
