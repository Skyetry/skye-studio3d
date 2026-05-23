import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';

import mayImage from '../assets/png/may.png';

import { HeaderCategories } from './HeaderCategories';

import { useAuthStore } from '../store/useAuthStore';

type AuthButtonProps = {
  isAuth: boolean;

  user: {
    name: string;
    email: string;
    role?: string;
  } | null;

  onOpenAuth: () => void;

  onLogout: () => void;
};

const AuthButton = ({
  isAuth,
  user,
  onOpenAuth,
  onLogout,
}: AuthButtonProps) => {
  if (isAuth && user) {
    return (
      <div className="flex items-center gap-3">
        <Link
          to="/profile"
          className="w-12 h-12 rounded-full bg-black text-white flex items-center justify-center text-2xl hover:scale-105 duration-200"
        >
          👤
        </Link>

        {(user.role === 'admin' || user.role === 'developer') && (
          <Link
            to="/admin"
            className="px-5 py-3 rounded-3xl bg-black text-white hover:bg-gray-800 active:scale-95 duration-200"
          >
            Админ
          </Link>
        )}

        <button
          type="button"
          onClick={onLogout}
          className="px-5 py-3 rounded-3xl bg-red-500 text-white hover:bg-red-600 active:scale-95 duration-200"
        >
          Выйти
        </button>
      </div>
    );
  }

  return (
    <button
      type="button"
      onClick={onOpenAuth}
      className="px-6 py-3 rounded-3xl bg-white shadow-md hover:bg-gray-100 active:scale-95 duration-200"
    >
      Войти
    </button>
  );
};

export const Header = () => {
  const [isSticky, setIsSticky] = useState(false);

  const [isAuthOpen, setIsAuthOpen] =
    useState(false);

  const [isRegister, setIsRegister] =
    useState(false);

  const {
    user,
    isAuth,
    login,
    register,
    logout,
  } = useAuthStore();

  const [name, setName] = useState('');

  const [email, setEmail] = useState('');

  const [password, setPassword] =
    useState('');

  useEffect(() => {
    const handleScroll = () => {
      setIsSticky(window.scrollY > 120);
    };

    window.addEventListener(
      'scroll',
      handleScroll
    );

    return () =>
      window.removeEventListener(
        'scroll',
        handleScroll
      );
  }, []);

const handleAuthSubmit = async () => {
  let success = false;

  if (isRegister) {
    success = await register(name, email, password);
  } else {
    success = await login(email, password);
  }

  if (!success) {
    return;
  }

  setIsAuthOpen(false);
  setName('');
  setEmail('');
  setPassword('');
};

  const authButtonProps = {
    isAuth,

    user,

    onOpenAuth: () => setIsAuthOpen(true),

    onLogout: logout,
  };

  return (
    <>
      <header className="relative w-full font-quicksand font-semibold text-lg text-defaultBlackV1 tracking-[-0.04em]">
        
        <div
          className={`hidden md:block transition-all duration-300 ${
            isSticky
              ? 'invisible h-0 opacity-0'
              : 'visible opacity-100'
          }`}
        >
          <div className="max-w-360 mx-auto w-full px-10 py-4">
            
            <div className="flex flex-row justify-between items-center">
              
              <div className="flex flex-row gap-4">
                
                <Link
                  to="/"
                  onClick={() =>
                    window.scrollTo(0, 0)
                  }
                >
                  <img
                    src={mayImage}
                    alt="Мяу"
                    className="w-32 h-auto"
                  />
                </Link>

                <div className="flex flex-col justify-center leading-none gap-1">
                  
                  <h1 className="text-4xl font-bold">
                    Skye Studio3D
                  </h1>

                  <div className="flex flex-row font-medium gap-1 text-base">
                    <p>Создание</p>

                    <p className="text-RedV1">
                      3д
                    </p>

                    <p>
                      моделей на заказ
                    </p>
                  </div>

                  <p className="text-RedV1 font-medium text-base">
                    Множество готовых
                    моделей
                  </p>
                </div>
              </div>

              <AuthButton
                {...authButtonProps}
              />
            </div>
          </div>
        </div>

        <div
          className={`w-full bg-white z-50 transition-all duration-300 ${
            isSticky
              ? 'fixed top-0 shadow-md border-b border-gray-200 py-2'
              : 'sticky top-0 md:relative py-3 md:py-0'
          }`}
        >
          <div className="max-w-360 mx-auto w-full px-5 md:px-6">
            
            <div className="flex flex-row items-center justify-between min-h-15">
              
              <div
                className={`flex items-center overflow-hidden transition-all duration-300 w-12 opacity-100 mr-2 md:mr-4 ${
                  !isSticky
                    ? 'md:w-0 md:opacity-0 md:mr-0'
                    : 'md:w-14'
                }`}
              >
                <Link
                  to="/"
                  onClick={() =>
                    window.scrollTo(0, 0)
                  }
                >
                  <img
                    src={mayImage}
                    alt="Мяу"
                    className="w-32 h-auto"
                  />
                </Link>
              </div>

              <div
                className={`flex-1 flex ${
                  isSticky
                    ? 'md:justify-center'
                    : 'md:justify-start'
                }`}
              >
                <HeaderCategories />
              </div>

              <div
                className={`w-auto opacity-100 ml-2 md:ml-4 ${
                  !isSticky
                    ? 'md:w-0 md:opacity-0 md:ml-0'
                    : ''
                }`}
              >
                <AuthButton
                  {...authButtonProps}
                />
              </div>
            </div>
          </div>
        </div>

        {isSticky && (
          <div className="hidden md:block h-20" />
        )}
      </header>

      {isAuthOpen && (
        <div className="fixed inset-0 z-100 bg-black/40 backdrop-blur-sm flex items-center justify-center px-5">
          
          <div className="w-full max-w-md bg-white rounded-[35px] p-8 shadow-2xl flex flex-col gap-5">
            
            <h2 className="text-4xl font-bold text-center font-quicksand">
              {isRegister
                ? 'Регистрация'
                : 'Вход'}
            </h2>

            {isRegister && (
              <input
                value={name}
                onChange={(event) =>
                  setName(
                    event.target.value
                  )
                }
                placeholder="Имя"
                className="w-full h-14 rounded-2xl bg-gray-100 px-5 text-xl outline-none"
              />
            )}

            <input
              value={email}
              onChange={(event) =>
                setEmail(
                  event.target.value
                )
              }
              placeholder="Почта"
              type="email"
              className="w-full h-14 rounded-2xl bg-gray-100 px-5 text-xl outline-none"
            />

            <input
              value={password}
              onChange={(event) =>
                setPassword(
                  event.target.value
                )
              }
              placeholder="Пароль"
              type="password"
              className="w-full h-14 rounded-2xl bg-gray-100 px-5 text-xl outline-none"
            />

            <button
              type="button"
              onClick={handleAuthSubmit}
              className="w-full h-14 rounded-2xl bg-red-500 text-white text-xl font-bold hover:bg-red-600 active:scale-95 duration-200"
            >
              {isRegister
                ? 'Зарегистрироваться'
                : 'Войти'}
            </button>

            <button
              type="button"
              onClick={() =>
                setIsRegister(
                  !isRegister
                )
              }
              className="text-gray-500 hover:text-black"
            >
              {isRegister
                ? 'Уже есть аккаунт? Войти'
                : 'Нет аккаунта? Зарегистрироваться'}
            </button>

            <button
              type="button"
              onClick={() =>
                setIsAuthOpen(false)
              }
              className="text-gray-400 hover:text-black"
            >
              Закрыть
            </button>
          </div>
        </div>
      )}
    </>
  );
};