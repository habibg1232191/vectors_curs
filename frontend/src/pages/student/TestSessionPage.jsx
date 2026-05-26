import { useCallback, useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { studentApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { useToast } from '../../components/Toast'
import { VectorViewer3D } from '../../components/VectorViewer3D'
import { formatAnswer, isScalarOperation, operationLabel } from '../../utils/labels'

export function TestSessionPage() {
  const { showToast } = useToast()
  const { testId } = useParams()
  const navigate = useNavigate()
  const [attempt, setAttempt] = useState(null)
  const [exercise, setExercise] = useState(null)
  const [progress, setProgress] = useState(null)
  const [scalar, setScalar] = useState('')
  const [vx, setVx] = useState('')
  const [vy, setVy] = useState('')
  const [vz, setVz] = useState('')
  const [result, setResult] = useState(null)
  const [show3d, setShow3d] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [finishing, setFinishing] = useState(false)
  const [movingNext, setMovingNext] = useState(false)

  const start = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const data = await studentApi.startTest(testId)
      setAttempt(data.attempt)
      setExercise(data.exercise)
      setProgress(data.progress)
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setLoading(false)
    }
  }, [showToast, testId])

  useEffect(() => { start() }, [start])

  const submit = async () => {
    setSubmitting(true)
    setError('')
    const body = isScalarOperation(exercise.operation)
      ? { answer: parseFloat(scalar) }
      : { answer_x: parseFloat(vx), answer_y: parseFloat(vy), answer_z: parseFloat(vz) }
    try {
      const res = await studentApi.submitAnswer(attempt.id, body)
      setResult(res)
      showToast({ message: res.correct ? 'Ответ принят: верно' : 'Ответ принят: есть ошибка', type: res.correct ? 'success' : 'warning' })
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSubmitting(false)
    }
  }

  const next = async () => {
    setMovingNext(true)
    const finished = result?.finished
    setResult(null)
    setScalar('')
    setVx('')
    setVy('')
    setVz('')
    if (finished) {
      navigate('/student/results')
      return
    }
    try {
      const data = await studentApi.getAttempt(attempt.id)
      if (!data.exercise || data.attempt?.status === 'completed') {
        navigate('/student/results')
        return
      }
      setAttempt(data.attempt)
      setExercise(data.exercise)
      setProgress(data.progress)
    } catch {
      navigate('/student/results')
    } finally {
      setMovingNext(false)
    }
  }

  const finish = async () => {
    if (!confirm('Завершить тест?')) return
    setFinishing(true)
    try {
      await studentApi.finishTest(attempt.id)
      showToast({ message: 'Тест завершен' })
      navigate('/student/results')
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setFinishing(false)
    }
  }

  if (loading) return <div className="page-center"><div className="spinner" /><p>Загрузка теста...</p></div>
  if (error && !exercise) return <p className="page-center alert alert-error">{error}</p>
  if (!exercise) return <p className="page-center">Тест завершён</p>

  return (
    <div className="test-session">
      <div className="progress-bar">
        <div className="progress-fill" style={{ width: `${progress?.percent || 0}%` }} />
        <span>Вопрос {progress?.current || 1} / {progress?.total || 1}</span>
      </div>

      <section className="card question-card">
        {error && <p className="alert alert-error">{error}</p>}
        <h2>{operationLabel(exercise.operation)}</h2>
        <p className="math">
          A = ({exercise.a_x}, {exercise.a_y}, {exercise.a_z})<br />
          B = ({exercise.b_x}, {exercise.b_y}, {exercise.b_z})
        </p>
        <button type="button" className="btn btn-secondary" onClick={() => setShow3d(true)}>Показать 3D</button>

        {isScalarOperation(exercise.operation) ? (
          <label className="answer-field">
            Ответ (число)
            <input type="number" step="any" value={scalar} onChange={(e) => setScalar(e.target.value)} />
          </label>
        ) : (
          <div className="row-3">
            <label>Ответ X<input type="number" step="any" value={vx} onChange={(e) => setVx(e.target.value)} /></label>
            <label>Ответ Y<input type="number" step="any" value={vy} onChange={(e) => setVy(e.target.value)} /></label>
            <label>Ответ Z<input type="number" step="any" value={vz} onChange={(e) => setVz(e.target.value)} /></label>
          </div>
        )}

        <div className="row-actions">
          <button type="button" className="btn btn-primary" onClick={submit} disabled={submitting || finishing}>
            {submitting ? 'Проверяем...' : 'Отправить ответ'}
          </button>
          <button type="button" className="btn btn-ghost" onClick={finish} disabled={finishing || submitting}>
            {finishing ? 'Завершаем...' : 'Завершить тест'}
          </button>
        </div>
      </section>

      <Modal open={!!result} title={result?.correct ? 'Правильно!' : 'Неправильно'} onClose={next}>
        {!result?.correct && (
          <p>Правильный ответ: <strong>{formatAnswer(result?.correct_answer)}</strong></p>
        )}
        <p>Ваш ответ: {formatAnswer(result?.user_answer)}</p>
        <p className="muted">Время проверки: {result?.time_ms} мс</p>
        <button type="button" className="btn btn-primary" onClick={next} disabled={movingNext}>
          {movingNext ? 'Загружаем...' : 'Далее'}
        </button>
      </Modal>

      <Modal open={show3d} title="3D визуализация" onClose={() => setShow3d(false)} wide>
        <VectorViewer3D
          ax={exercise.a_x} ay={exercise.a_y} az={exercise.a_z}
          bx={exercise.b_x} by={exercise.b_y} bz={exercise.b_z}
        />
      </Modal>
    </div>
  )
}
