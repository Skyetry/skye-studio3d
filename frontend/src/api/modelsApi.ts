import { models, type ModelCard, type ModelCategory } from '../data/info';

export async function getModelsByCategory(
  category: ModelCategory,
  limit?: number
): Promise<ModelCard[]> {
  return new Promise((resolve) => {
    setTimeout(() => {
      const filteredModels = models.filter(
        (model) => model.category === category
      );

      if (limit) {
        resolve(filteredModels.slice(0, limit));
      } else {
        resolve(filteredModels);
      }
    }, 300);
  });
}

export async function getModelById(
  id: number
): Promise<ModelCard | undefined> {
  return new Promise((resolve) => {
    setTimeout(() => {
      resolve(models.find((model) => model.id === id));
    }, 300);
  });
}

export async function getDiscountModels(
  limit?: number
): Promise<ModelCard[]> {
  return new Promise((resolve) => {
    setTimeout(() => {
      const discountModels = models
        .filter(
          (model) =>
            model.isDiscounted === true
        )
        .sort(() => Math.random() - 0.5);

      if (limit) {
        resolve(discountModels.slice(0, limit));
      } else {
        resolve(discountModels);
      }
    }, 300);
  });
}