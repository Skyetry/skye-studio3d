import type { ModelCard } from '../data/info';

const ORDERS_URL = 'http://localhost:8082';

type CartItem = ModelCard & {
  quantity: number;
};

export type OrderItem = {
  id: number;
  modelId: number;
  title: string;
  imageUrl: string;
  quantity: number;
  price: number;
};

export type Order = {
  id: number;
  userEmail: string;
  totalPrice: number;
  status: string;
  items: OrderItem[];
};

export async function createOrderRequest(
  userEmail: string,
  totalPrice: number,
  items: CartItem[]
) {
  const response = await fetch(`${ORDERS_URL}/orders`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      userEmail,
      totalPrice,
      items: items.map((item) => ({
        modelId: item.id,
        quantity: item.quantity,
        price:
          item.isDiscounted && item.discountPrice
            ? item.discountPrice
            : item.price,
      })),
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error);
  }

  return response.json();
}

export async function getOrdersByEmail(
  email: string
): Promise<Order[]> {
  const response = await fetch(
    `${ORDERS_URL}/orders?email=${email}`
  );

  if (!response.ok) {
    throw new Error('Ошибка загрузки заказов');
  }

  return response.json();
}