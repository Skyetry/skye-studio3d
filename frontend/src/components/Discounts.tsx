import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import ModelCardV2 from './Buttons/ModelCardV2';

import { getDiscountModels } from '../api/modelsApi';

import type { ModelCard } from '../data/info';

export const Discounts = () => {
  const [cards, setCards] = useState<ModelCard[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    async function loadCards() {
      try {
        setIsLoading(true);

        const data = await getDiscountModels(5);

        const shuffled = [...data].sort(
          () => Math.random() - 0.5
        );

        setCards(shuffled);
      } catch (error) {
        console.error(error);

        setError('Ошибка загрузки моделей');
      } finally {
        setIsLoading(false);
      }
    }

    loadCards();
  }, []);

  if (error) {
    return (
      <p className="text-red-500 text-2xl">
        {error}
      </p>
    );
  }

  return (
    <section className="max-w-360 w-full mx-auto px-10 mb-20 pt-10 flex flex-col gap-10">
      <div className="flex flex-col gap-1 font-quicksand">
        <h1 className="text-4xl font-bold text-defaultBlackV1">
          Акции
        </h1>

        <h2 className="text-2xl font-medium text-gray-500">
          Скидки на модели
        </h2>
      </div>

      {isLoading ? (
        <p className="text-2xl text-gray-500">
          Загрузка...
        </p>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-5 gap-4">
          {cards.map((card) => (
            <Link
              key={card.id}
              to={`/models/${card.id}`}
            >
              <ModelCardV2
                id={card.id}
                title={card.title}
                imageUrl={card.imageUrl}
                price={
                  card.discountPrice ??
                  card.price
                }
                oldPrice={card.price}
              />
            </Link>
          ))}
        </div>
      )}
    </section>
  );
};