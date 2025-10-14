import type { Metadata } from 'next'
import { Inter } from 'next/font/google'
import './globals.css'
import { Header } from '@/components/layout/Header'
import { Footer } from '@/components/layout/Footer'
import { ErrorBoundary } from '@/components/ErrorBoundary'
import { ToastProvider } from '@/components/ui/Toast'

const inter = Inter({ subsets: ['latin'] })

export const metadata: Metadata = {
  title: 'MyPortfolio',
  description: 'Demonstration of my past experiences, achievements and skills',
  keywords: ['portfolio', 'developer', 'projects', 'typescript', 'go'],
  authors: [{ name: 'Your Name' }],
  metadataBase: new URL('http://localhost:3000'),
  openGraph: {
    title: 'MyPortfolio',
    description: 'Demonstration of my past experiences, achievements and skills',
    type: 'website',
  },
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body className={inter.className}>
        <ErrorBoundary>
          <ToastProvider>
            <div className="min-h-screen flex flex-col">
              <Header />
              <main className="flex-1">
                {children}
              </main>
              <Footer />
            </div>
          </ToastProvider>
        </ErrorBoundary>
      </body>
    </html>
  )
}