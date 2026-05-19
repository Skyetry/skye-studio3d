import { create } from 'zustand';

type CustomOrder = {
  id: number;

  title: string;

  description: string;

  budget: number;

  status:
    | 'pending'
    | 'inProgress'
    | 'done';
};

type CustomOrderStore = {
  customOrders: CustomOrder[];

  addCustomOrder: (
    order: CustomOrder
  ) => void;
};

export const useCustomOrderStore =
  create<CustomOrderStore>((set) => ({
    customOrders: [],

    addCustomOrder: (order) => {
      set((state) => ({
        customOrders: [
          ...state.customOrders,
          order,
        ],
      }));
    },
  }));