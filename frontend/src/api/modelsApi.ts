import type {
  ModelCard,
  ModelCategory,
} from '../data/info';

const API_URL = 'http://localhost:8081';

export async function getModelsByCategory(
  category: ModelCategory,
  limit?: number
): Promise<ModelCard[]> {
  const response = await fetch(
    `${API_URL}/models?category=${category}`
  );

  if (!response.ok) {
    throw new Error('Failed to load models');
  }

  const models: ModelCard[] =
    await response.json();

  if (limit) {
    return models.slice(0, limit);
  }

  return models;
}

export async function getModelById(
  id: number
): Promise<ModelCard | undefined> {
  const response = await fetch(
    `${API_URL}/models/${id}`
  );

  if (!response.ok) {
    return undefined;
  }

  return response.json();
}
export async function getModels(): Promise<ModelCard[]> {
  const response = await fetch('http://localhost:8081/models');

  if (!response.ok) {
    throw new Error('Failed to load models');
  }

  return response.json();
}
export async function getDiscountModels(
  limit?: number
): Promise<ModelCard[]> {
  const response = await fetch(
    `${API_URL}/models`
  );

  if (!response.ok) {
    throw new Error(
      'Failed to load discount models'
    );
  }

  const models: ModelCard[] =
    await response.json();

  const discountModels = models.filter(
    (model) => model.isDiscounted
  );

  if (limit) {
    return discountModels.slice(0, limit);
  }

  return discountModels;
}