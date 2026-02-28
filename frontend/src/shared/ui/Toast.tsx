import { createContext, useCallback, useContext, useState, type ReactNode } from 'react'

type ToastType = 'success' | 'error' | 'info'

interface ToastMessage {
  id: number
  type: ToastType
  text: string
}

interface ToastContextValue {
  show: (text: string, type?: ToastType) => void
  success: (text: string) => void
  error: (text: string) => void
}

const ToastContext = createContext<ToastContextValue | null>(null)

export function useToast() {
  const ctx = useContext(ToastContext)
  if (!ctx) throw new Error('useToast must be used within ToastProvider')
  return ctx
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [messages, setMessages] = useState<ToastMessage[]>([])
  const idRef = { current: 0 }

  const show = useCallback((text: string, type: ToastType = 'info') => {
    const id = ++idRef.current
    setMessages((prev) => [...prev, { id, type, text }])
    setTimeout(() => setMessages((prev) => prev.filter((m) => m.id !== id)), 4000)
  }, [])

  const success = useCallback((text: string) => show(text, 'success'), [show])
  const error = useCallback((text: string) => show(text, 'error'), [show])

  return (
    <ToastContext.Provider value={{ show, success, error }}>
      {children}
      <div className="fixed bottom-4 right-4 z-[100] flex flex-col gap-2" aria-live="polite">
        {messages.map((m) => (
          <div
            key={m.id}
            role="alert"
            className={`
              rounded-lg px-4 py-3 shadow-lg
              ${m.type === 'error' ? 'bg-red-600 text-white' : m.type === 'success' ? 'bg-emerald-600 text-white' : 'bg-slate-800 text-white'}
            `}
          >
            {m.text}
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  )
}
