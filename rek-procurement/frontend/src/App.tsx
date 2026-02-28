import { useNavigate } from 'react-router-dom'
import { useEffect } from 'react'
import { BrowserRouter } from 'react-router-dom'
import { AuthProvider } from '@/app/providers/AuthProvider'
import { ToastProvider } from '@/shared/ui/Toast'
import { AppRoutes } from '@/app/router/routes'
import { setOn401 } from '@/shared/api/client'

function AppInner() {
  const navigate = useNavigate()
  useEffect(() => {
    setOn401(() => navigate('/login', { replace: true }))
    return () => setOn401(() => {})
  }, [navigate])
  return <AppRoutes />
}

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <ToastProvider>
          <AppInner />
        </ToastProvider>
      </AuthProvider>
    </BrowserRouter>
  )
}
