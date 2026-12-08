import { lazy, Suspense, useEffect } from 'react'
import App from './App'
import { staffPanelHref } from './api'

const AdminApp = lazy(() => import('./components/AdminApp'))

function AdminRedirect() {
  useEffect(() => { location.replace(staffPanelHref) }, [])
  return <main className="route-loading">
    <h1>Панель проверяющего</h1>
    <a href={staffPanelHref}>Перейти на защищённый адрес</a>
  </main>
}

export default function MainRouter() {
  const adminRoute = location.pathname === '/admin' || location.pathname === '/admin/'
  if (adminRoute && staffPanelHref !== '/admin') return <AdminRedirect />
  return <Suspense fallback={<p role="status">Загружаем JudgeRigid…</p>}>
    {adminRoute ? <AdminApp /> : <App />}
  </Suspense>
}
