import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import type {
  ModelCard,
  ModelCategory,
} from '../data/info';

import {
  getModelsByCategory,
  getDiscountModels,
} from '../api/modelsApi';

import ModelCardV3 from './Buttons/ModelCardV3';

type CategoryPagePrefabProps = {
  title: string;

  category?: ModelCategory;

  isDiscountPage?: boolean;
};

export const CategoryPagePrefab = ({
  title,
  category,
  isDiscountPage = false,
}: CategoryPagePrefabProps) => {
  const [models, setModels] = useState<ModelCard[]>([]);

  const [isLoading, setIsLoading] =
    useState(true);

  useEffect(() => {
    async function loadModels() {
      try {
        setIsLoading(true);

        let data: ModelCard[] = [];

        if (isDiscountPage) {
          data = await getDiscountModels();
        } else if (category) {
          data = await getModelsByCategory(
            category
          );
        }

        setModels(data);
      } catch (error) {
        console.error(error);
      } finally {
        setIsLoading(false);
      }
    }

    loadModels();
  }, [category, isDiscountPage]);

  return (
    <main className="w-full max-w-360 mx-auto px-6 md:px-10 pt-24 pb-20 min-h-screen">
      <h1 className="text-4xl font-bold font-quicksand mb-8">
        {title}
      </h1>

      {isLoading ? (
        <p className="text-2xl text-gray-500">
          Загрузка...
        </p>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5 gap-6">
          {models.map((model) => (
            <Link
              key={model.id}
              to={`/models/${model.id}`}
            >
              <ModelCardV3 {...model} />
            </Link>
          ))}
        </div>
      )}
    </main>
  );
};