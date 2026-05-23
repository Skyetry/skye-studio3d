const AUTH_URL = 'http://localhost:8080';

export async function registerRequest(
  name: string,
  email: string,
  password: string
) {
  const response = await fetch(`${AUTH_URL}/auth/register`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ name, email, password }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error);
  }
}

export async function loginRequest(
  email: string,
  password: string
) {
  const response = await fetch(`${AUTH_URL}/auth/login`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ email, password }),
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error);
  }

  return response.json();
}