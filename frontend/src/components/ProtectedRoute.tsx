import { Navigate } from 'react-router-dom';

import { useAuthStore } from '../store/useAuthStore';

type ProtectedRouteProps = {
  children: React.ReactNode;
};

export const ProtectedRoute = ({
  children,
}: ProtectedRouteProps) => {
  const isAuth = useAuthStore((state) => state.isAuth);

  if (!isAuth) {
    return <Navigate to="/" replace />;
  }

  return children;
};