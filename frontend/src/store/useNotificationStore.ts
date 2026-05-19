import { create } from 'zustand';

export type NotificationType =
  | 'success'
  | 'error'
  | 'info';

type Notification = {
  id: number;

  message: string;

  type: NotificationType;
};

type NotificationStore = {
  notifications: Notification[];

  addNotification: (
    message: string,
    type: NotificationType
  ) => void;

  removeNotification: (id: number) => void;
};

export const useNotificationStore =
  create<NotificationStore>((set) => ({
    notifications: [],

    addNotification: (message, type) => {
      const id = Date.now();

      set((state) => ({
        notifications: [
          ...state.notifications,
          {
            id,
            message,
            type,
          },
        ],
      }));

      setTimeout(() => {
        set((state) => ({
          notifications:
            state.notifications.filter(
              (item) => item.id !== id
            ),
        }));
      }, 3000);
    },

    removeNotification: (id) => {
      set((state) => ({
        notifications:
          state.notifications.filter(
            (item) => item.id !== id
          ),
      }));
    },
  }));