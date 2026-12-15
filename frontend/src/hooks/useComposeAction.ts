import { useCallback } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'

export function useComposeAction() {
  const navigate = useNavigate()
  const location = useLocation()

  return useCallback(() => {
    const input = document.getElementById('composer-input')
    if (location.pathname === '/' && input instanceof HTMLTextAreaElement) {
      const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
      input.scrollIntoView({ behavior: reduceMotion ? 'auto' : 'smooth', block: 'center' })
      input.focus({ preventScroll: true })
      return
    }
    navigate('/#composer')
  }, [location.pathname, navigate])
}
