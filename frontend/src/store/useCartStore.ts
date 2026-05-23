import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import type { ModelCard } from '../data/info';

type CartItem = ModelCard & {
  quantity: number;
};

type CartStore = {
  cart: CartItem[];

  addToCart: (model: ModelCard) => void;

  decreaseQuantity: (id: number) => void;

  removeOneFromCart: (id: number) => void;

  removeFromCart: (id: number) => void;

  clearCart: () => void;

  totalPrice: () => number;
};

export const useCartStore = create<CartStore>()(
  persist(
    (set, get) => ({
      cart: [],

      addToCart: (model) => {
        const existing = get().cart.find(
          (item) => item.id === model.id
        );

        if (existing) {
          set((state) => ({
            cart: state.cart.map((item) =>
              item.id === model.id
                ? {
                    ...item,
                    quantity: item.quantity + 1,
                  }
                : item
            ),
          }));

          return;
        }

        set((state) => ({
          cart: [
            ...state.cart,
            {
              ...model,
              quantity: 1,
            },
          ],
        }));
      },

      decreaseQuantity: (id) => {
        set((state) => ({
          cart: state.cart
            .map((item) =>
              item.id === id
                ? {
                    ...item,
                    quantity: item.quantity - 1,
                  }
                : item
            )
            .filter(
              (item) => item.quantity > 0
            ),
        }));
      },

      removeOneFromCart: (id) => {
        set((state) => ({
          cart: state.cart
            .map((item) =>
              item.id === id
                ? {
                    ...item,
                    quantity: item.quantity - 1,
                  }
                : item
            )
            .filter(
              (item) => item.quantity > 0
            ),
        }));
      },

      removeFromCart: (id) => {
        set((state) => ({
          cart: state.cart.filter(
            (item) => item.id !== id
          ),
        }));
      },

      clearCart: () => {
        set({
          cart: [],
        });
      },

      totalPrice: () => {
        return get().cart.reduce(
          (acc, item) => {
            const finalPrice =
              item.isDiscounted &&
              item.discountPrice
                ? item.discountPrice
                : item.price;

            return (
              acc +
              finalPrice * item.quantity
            );
          },
          0
        );
      },
    }),
    {
      name: 'cart-storage',
    }
  )
);