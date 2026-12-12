import LoginPage from './page/login/LoginPage'
import { Navigate, Route, Routes } from 'react-router-dom'
import HomePage from './page/home/HomePage'
import RecommendationsPage from './page/recommendations/RecommendationsPage'
import PortfolioPage from './page/portfolio/PortfolioPage'
import StrategiesPage from './page/strategies/StrategiesPage'
import StrategyPage from './page/strategy/StrategyPage'
import StockPage from './page/stock/StockPage'
import SignalPage from './page/signal/SignalPage'

function RequireAuth({ children }: { children: React.ReactNode }) {
  const token = localStorage.getItem('token')
  if (!token) {
    return <Navigate to="/login" replace />
  }

  return <>{children}</>
}

const protectedRoutes: { path: string, element: React.ReactNode }[] = [
  { path: '/', element: <HomePage /> },
  { path: '/recommendations', element: <RecommendationsPage /> },
  { path: '/recommendations/:strategyId/:code', element: <SignalPage /> },
  { path: '/portfolio', element: <PortfolioPage /> },
  { path: '/strategies', element: <StrategiesPage /> },
  { path: '/strategies/:id', element: <StrategyPage /> },
  { path: '/stock/:code', element: <StockPage /> },
]

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      {protectedRoutes.map((r) => (
        <Route key={r.path} path={r.path} element={<RequireAuth>{r.element}</RequireAuth>} />
      ))}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
