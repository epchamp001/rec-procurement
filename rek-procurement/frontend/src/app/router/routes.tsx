import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import { RequireAuth } from '@/app/router/guards'
import { RequireAdmin } from '@/app/router/guards'
import { AppLayout } from '@/app/layout/AppLayout'
import { LoginPage } from '@/pages/login/LoginPage'
import { MePage } from '@/pages/me/MePage'
import { CatalogPage } from '@/pages/catalog/CatalogPage'
import { AdminUsersPage } from '@/pages/admin/users/AdminUsersPage'
import { AdminAuditPage } from '@/pages/admin/audit/AdminAuditPage'

export function AppRoutes() {
  const location = useLocation()
  const from = (location.state as { from?: { pathname: string } })?.from?.pathname ?? '/me'

  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route
        path="/"
        element={
          <RequireAuth>
            <AppLayout />
          </RequireAuth>
        }
      >
        <Route index element={<Navigate to="/me" replace />} />
        <Route path="me" element={<MePage />} />
        <Route path="catalog/:type" element={<CatalogPage />} />
        <Route
          path="admin/users"
          element={
            <RequireAdmin>
              <AdminUsersPage />
            </RequireAdmin>
          }
        />
        <Route
          path="admin/audit"
          element={
            <RequireAdmin>
              <AdminAuditPage />
            </RequireAdmin>
          }
        />
      </Route>
      <Route path="*" element={<Navigate to={from} replace />} />
    </Routes>
  )
}
