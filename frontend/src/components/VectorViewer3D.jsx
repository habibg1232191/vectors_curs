import { useEffect, useRef } from 'react'
import * as THREE from 'three'

export function VectorViewer3D({ ax = 0, ay = 0, az = 0, bx = 0, by = 0, bz = 0, result }) {
  const mountRef = useRef(null)

  useEffect(() => {
    const el = mountRef.current
    if (!el) return undefined

    const w = el.clientWidth || 400
    const h = el.clientHeight || 280

    const scene = new THREE.Scene()
    scene.background = new THREE.Color(0x0f172a)

    const camera = new THREE.PerspectiveCamera(50, w / h, 0.1, 100)
    camera.position.set(6, 5, 8)
    camera.lookAt(0, 0, 0)

    const renderer = new THREE.WebGLRenderer({ antialias: true })
    renderer.setSize(w, h)
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
    el.innerHTML = ''
    el.appendChild(renderer.domElement)

    const grid = new THREE.GridHelper(10, 10, 0x334155, 0x1e293b)
    scene.add(grid)
    const axes = new THREE.AxesHelper(4)
    scene.add(axes)

    const makeArrow = (x, y, z, color) => {
      const dir = new THREE.Vector3(x, y, z).normalize()
      const len = Math.sqrt(x * x + y * y + z * z) || 0.01
      return new THREE.ArrowHelper(dir, new THREE.Vector3(0, 0, 0), len, color, 0.2, 0.12)
    }

    scene.add(makeArrow(ax, ay, az, 0x38bdf8))
    scene.add(makeArrow(bx, by, bz, 0xf472b6))

    if (result?.x != null) {
      scene.add(makeArrow(result.x, result.y, result.z, 0x4ade80))
    }

    let frameId
    const animate = () => {
      frameId = requestAnimationFrame(animate)
      scene.rotation.y += 0.004
      renderer.render(scene, camera)
    }
    animate()

    const onResize = () => {
      const nw = el.clientWidth || w
      const nh = el.clientHeight || h
      camera.aspect = nw / nh
      camera.updateProjectionMatrix()
      renderer.setSize(nw, nh)
    }
    window.addEventListener('resize', onResize)

    return () => {
      cancelAnimationFrame(frameId)
      window.removeEventListener('resize', onResize)
      renderer.dispose()
      el.innerHTML = ''
    }
  }, [ax, ay, az, bx, by, bz, result])

  return (
    <div className="vector-3d-wrap">
      <div ref={mountRef} className="vector-3d-canvas" />
      <div className="vector-legend">
        <span className="leg-a">A</span>
        <span className="leg-b">B</span>
        {result && <span className="leg-r">Результат</span>}
      </div>
    </div>
  )
}
