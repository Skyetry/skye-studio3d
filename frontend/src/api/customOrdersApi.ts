const ORDERS_URL = 'http://localhost:8082';

export type CustomOrder = {
  id: number;
  userEmail: string;
  description: string;
  imageUrl: string;
  status: string;
};

export async function createCustomOrderRequest(
  userEmail: string,
  description: string,
  imageUrl: string
) {
  const response = await fetch(`${ORDERS_URL}/custom-orders`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      userEmail,
      description,
      imageUrl,
    }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error);
  }

  return response.json();
}

export async function getCustomOrdersByEmail(
  email: string
): Promise<CustomOrder[]> {
  const response = await fetch(
    `${ORDERS_URL}/custom-orders?email=${email}`
  );

  if (!response.ok) {
    throw new Error('Ошибка загрузки кастомных заказов');
  }

  return response.json();
}