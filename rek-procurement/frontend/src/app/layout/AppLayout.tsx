import { Outlet } from 'react-router-dom'
import { Sidebar } from '@/app/layout/Sidebar'
import { Topbar } from '@/app/layout/Topbar'

export function AppLayout() {
  return (
    <div className="flex min-h-screen bg-surface bg-grid-pattern bg-grid">
      <Sidebar />
      <div className="flex flex-1 flex-col lg:pl-56">
        <Topbar />
        <main className="flex-1 p-4 md:p-6" id="main-content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
