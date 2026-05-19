import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { ModelCard } from '../data/info';

type FavoritesStore = {
  favorites: ModelCard[];
  toggleFavorite: (model: ModelCard) => void;
  removeFavorite: (id: number) => void;
};

export const useFavoritesStore = create<FavoritesStore>()(
  persist(
    (set, get) => ({
      favorites: [],

      toggleFavorite: (model) => {
        const exists = get().favorites.some((item) => item.id === model.id);

        set({
          favorites: exists
            ? get().favorites.filter((item) => item.id !== model.id)
            : [...get().favorites, model],
        });
      },

      removeFavorite: (id) =>
        set((state) => ({
          favorites: state.favorites.filter((item) => item.id !== id),
        })),
    }),
    { name: 'favorites-storage' }
  )
);