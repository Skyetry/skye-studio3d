const ADMIN_URL = 'http://localhost:8083/admin';

export type AdminUser = {
  id: number;
  name: string;
  email: string;
  role: 'user' | 'developer' | 'admin';
  createdAt: string;
};

export type AdminOrderItem = {
  id: number;
  modelId: number;
  title: string;
  imageUrl: string;
  quantity: number;
  price: number;
};

export type AdminOrder = {
  id: number;
  userEmail: string;
  totalPrice: number;
  status: string;
  createdAt: string;
  items: AdminOrderItem[];
};

export type AdminCustomOrder = {
  id: number;
  userEmail: string;
  description: string;
  imageUrl: string;
  status: string;
  createdAt: string;
};

export type AdminModel = {
  id: number;
  title: string;
  imageUrl: string;
  category: string;
  price: number;
  isDiscounted: boolean;
  discountPrice: number;
  views: number;
  comments: number;
  stars: number;
  createdAt: string;
};

export type AdminModelInput = {
  title: string;
  imageUrl: string;
  category: string;
  price: number;
  isDiscounted: boolean;
  discountPrice: number;
  views: number;
  comments: number;
  stars: number;
};

type ErrorResponse = {
  error?: string;
  message?: string;
};

async function adminRequest<T>(
  path: string,
  token: string,
  options: RequestInit = {},
): Promise<T> {
  const response = await fetch(`${ADMIN_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      Authorization: `Bearer ${token}`,
      ...(options.headers ?? {}),
    },
  });

  const contentType = response.headers.get('content-type');
  const data = contentType?.includes('application/json')
    ? await response.json()
    : null;

  if (!response.ok) {
    const errorData = data as ErrorResponse | null;
    throw new Error(errorData?.error ?? errorData?.message ?? 'Ошибка admin-service');
  }

  return data as T;
}

export function getUsers(token: string) {
  return adminRequest<AdminUser[]>('/users', token);
}

export function updateUserRole(id: number, role: AdminUser['role'], token: string) {
  return adminRequest<{ message: string }>(`/users/${id}/role`, token, {
    method: 'PATCH',
    body: JSON.stringify({ role }),
  });
}

export function getOrders(token: string) {
  return adminRequest<AdminOrder[]>('/orders', token);
}

export function updateOrderStatus(id: number, status: string, token: string) {
  return adminRequest<{ message: string }>(`/orders/${id}/status`, token, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
}

export function getCustomOrders(token: string) {
  return adminRequest<AdminCustomOrder[]>('/custom-orders', token);
}

export function updateCustomOrderStatus(id: number, status: string, token: string) {
  return adminRequest<{ message: string }>(`/custom-orders/${id}/status`, token, {
    method: 'PATCH',
    body: JSON.stringify({ status }),
  });
}

export function getModels(token: string) {
  return adminRequest<AdminModel[]>('/models', token);
}

export function createModel(model: AdminModelInput, token: string) {
  return adminRequest<AdminModel>('/models', token, {
    method: 'POST',
    body: JSON.stringify(model),
  });
}

export function updateModel(id: number, model: AdminModelInput, token: string) {
  return adminRequest<AdminModel>(`/models/${id}`, token, {
    method: 'PATCH',
    body: JSON.stringify(model),
  });
}

export function deleteModel(id: number, token: string) {
  return adminRequest<{ message: string }>(`/models/${id}`, token, {
    method: 'DELETE',
  });
}
