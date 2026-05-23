import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import {
  loginRequest,
  registerRequest,
} from '../api/authApi';

type Role = 'user' | 'developer' | 'admin';

type SafeUser = {
  name: string;
  email: string;
  role: Role;
};

type AuthStore = {
  user: SafeUser | null;
  token: string | null;
  isAuth: boolean;
  error: string;

  login: (
    email: string,
    password: string
  ) => Promise<boolean>;

  register: (
    name: string,
    email: string,
    password: string
  ) => Promise<boolean>;

  logout: () => void;
};

export const useAuthStore = create<AuthStore>()(
  persist(
    (set) => ({
      user: null,
      token: null,
      isAuth: false,
      error: '',

      login: async (email, password) => {
        try {
          const data = await loginRequest(
            email,
            password
          );

          set({
            user: data.user,
            token: data.token,
            isAuth: true,
            error: '',
          });

          return true;
        } catch (error) {
          set({
            user: null,
            token: null,
            isAuth: false,
            error:
              error instanceof Error
                ? error.message
                : 'Ошибка входа',
          });

          return false;
        }
      },

      register: async (
        name,
        email,
        password
      ) => {
        try {
          await registerRequest(
            name,
            email,
            password
          );

          const data = await loginRequest(
            email,
            password
          );

          set({
            user: data.user,
            token: data.token,
            isAuth: true,
            error: '',
          });

          return true;
        } catch (error) {
          set({
            user: null,
            token: null,
            isAuth: false,
            error:
              error instanceof Error
                ? error.message
                : 'Ошибка регистрации',
          });

          return false;
        }
      },

      logout: () => {
        set({
          user: null,
          token: null,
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