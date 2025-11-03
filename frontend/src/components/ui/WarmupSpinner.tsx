"use client"

import React, { useEffect, useState } from 'react'
import { Spinner } from '@/components/ui/Spinner'

interface WarmupSpinnerProps {
  className?: string
  size?: 'sm' | 'md' | 'lg'
}

export const WarmupSpinner: React.FC<WarmupSpinnerProps> = ({ className, size = 'lg' }) => {
  const [seconds, setSeconds] = useState(0)

  useEffect(() => {
    const interval = setInterval(() => setSeconds((s) => s + 1), 1000)
    return () => clearInterval(interval)
  }, [])

  let message = 'Loading...'
  if (seconds >= 3 && seconds < 10) message = 'Warming up the backend, please wait...'
  if (seconds >= 10 && seconds < 20) message = 'Still waking up (free tier may take ~20–30s)...'
  if (seconds >= 20) message = 'Almost there... thanks for your patience!'

  return (
    <div className={className}>
      <div className="flex flex-col items-center gap-3">
        <Spinner size={size} />
        <p className="text-sm text-slate-600 dark:text-slate-300 text-center">
          {message}
        </p>
      </div>
    </div>
  )
}


