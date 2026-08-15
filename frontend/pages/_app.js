import { useEffect } from 'react';
import { useRouter } from 'next/router';
import '../styles/globals.css';
import { userStorage } from '../lib/api';

const publicPaths = ['/login'];

export default function App({ Component, pageProps }) {
  const router = useRouter();

  useEffect(() => {
    const checkAuth = () => {
      const isAuthenticated = userStorage.isAuthenticated();
      const isPublicPath = publicPaths.includes(router.pathname);

      if (typeof window !== 'undefined') {
        if (!isAuthenticated && !isPublicPath) {
          router.push('/login');
          return false;
        }
        if (isAuthenticated && router.pathname === '/login') {
          router.push('/');
          return false;
        }
      }
      return true;
    };

    checkAuth();

    router.events.on('routeChangeStart', checkAuth);
    return () => {
      router.events.off('routeChangeStart', checkAuth);
    };
  }, [router]);

  return <Component {...pageProps} />;
}
