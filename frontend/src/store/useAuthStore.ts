import { create } from 'zustand';
import { persist } from 'zustand/middleware';

type Role = 'user' | 'developer';

type User = {
  name: string;
  email: string;
  password: string;
  role: Role;
};

const users: User[] = [
  {
    name: 'Обычный пользователь',
    email: 'user@mail.com',
    password: '123456',
    role: 'user',
  },
  {
    name: 'Разработчик',
    email: 'dev@mail.com',
    password: '123456',
    role: 'developer',
  },
];

type SafeUser = {
  name: string;
  email: string;
  role: Role;
};

type AuthStore = {
  user: SafeUser | null;

  isAuth: boolean;

  error: string;

  login: (
    email: string,
    password: string
  ) => boolean;

  register: (
    name: string,
    email: string,
    password: string
  ) => boolean;

  logout: () => void;
};

export const useAuthStore =
  create<AuthStore>()(
    persist(
      (set) => ({
        user: null,

        isAuth: false,

        error: '',

        login: (email, password) => {
          const foundUser = users.find(
            (user) =>
              user.email === email &&
              user.password === password
          );

          if (!foundUser) {
            set({
              error:
                'Неверная почта или пароль',
            });

            return false;
          }

          const safeUser: SafeUser = {
            name: foundUser.name,
            email: foundUser.email,
            role: foundUser.role,
          };

          set({
            user: safeUser,

            isAuth: true,

            error: '',
          });

          return true;
        },

        register: (
          name,
          email,
          password
        ) => {
          if (
            !name ||
            !email ||
            !password
          ) {
            set({
              error:
                'Заполните все поля',
            });

            return false;
          }

          if (password.length < 6) {
            set({
              error:
                'Пароль должен быть минимум 6 символов',
            });

            return false;
          }

          const safeUser: SafeUser = {
            name,
            email,
            role: 'user',
          };

          set({
            user: safeUser,

            isAuth: true,

            error: '',
          });

          return true;
        },

        logout: () => {
          set({
            user: null,

            isAuth: false,

            error: '',
          });
        },
      }),
      {
        name: 'auth-storage',
      }
    )
  );