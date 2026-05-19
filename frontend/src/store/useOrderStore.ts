import { create } from 'zustand';
import { persist } from 'zustand/middleware';

import type { ModelCard } from '../data/info';

type OrderItem = ModelCard & {
  quantity: number;
};

export type OrderStatus = 'success' | 'error';

type Order = {
  id: number;
  email: string;
  region: string;
  city?: string;
  address?: string;
  index?: string;
  items: OrderItem[];
  totalPrice: number;
  createdAt: string;
  status: OrderStatus;
};

type CustomOrder = {
  id: number;
  email: string;
  region: string;
  description: string;
  imageName?: string;
  createdAt: string;
  status: 'pending';
};

type OrderStore = {
  orders: Order[];
  customOrders: CustomOrder[];

  addOrder: (order: Order) => void;
  addCustomOrder: (order: CustomOrder) => void;
};

export const useOrderStore = create<OrderStore>()(
  persist(
    (set) => ({
      orders: [],
      customOrders: [],

      addOrder: (order) =>
        set((state) => ({
          orders: [order, ...state.orders],
        })),

      addCustomOrder: (order) =>
        set((state) => ({
          customOrders: [order, ...state.customOrders],
        })),
    }),
    {
      name: 'orders-storage',
    }
  )
);