import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';

import ModelCardV3 from '../Buttons/ModelCardV3';
import { getModelsByCategory } from '../../api/modelsApi';

import type {
  ModelCard,
  ModelCategory,
} from '../../data/info';

type ModelPrefabProps = {
  title: string;
  subtitle: string;
  category: ModelCategory;
  limit?: number;
  moreLink: string;
};

export const ModelPrefab = ({
  title,
  subtitle,
  category,
  limit,
  moreLink,
}: ModelPrefabProps) => {
  const [cards, setCards] = useState<ModelCard[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    async function loadCards() {
      try {
        setIsLoading(true);

        const data = await getModelsByCategory(category, limit);

        setCards(data);
      } catch (error) {
        console.error(error);
      } finally {
        setIsLoading(false);
      }
    }

    loadCards();
  }, [category, limit]);

  return (
    <section className="max-w-360 w-full mx-auto px-10 mb-20 pt-10 flex flex-col gap-10">
      <div className="flex flex-col gap-1 font-quicksand">
        <h1 className="text-4xl font-bold text-defaultBlackV1">
          {title}
        </h1>

        <h2 className="text-2xl font-medium text-gray-500">
          {subtitle}
        </h2>
      </div>

      {isLoading ? (
        <p className="text-2xl font-quicksand text-gray-500">
          Загрузка...
        </p>
      ) : (
        <div className="w-full">
          <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 gap-4">
            {cards.map((card) => (
              <Link key={card.id} to={`/models/${card.id}`}>
                <ModelCardV3 {...card} />
              </Link>
            ))}
          </div>
        </div>
      )}

      <Link
        to={moreLink}
        className="flex mx-auto w-60 h-20 items-center justify-center bg-white backdrop-blur-md rounded-4xl text-defaultBlackV1 cursor-pointer active:scale-110
        hover:bg-gray-200 drop-shadow-[0_10px_20px_rgba(0,0,0,0.2)] hover:scale-105 ease-in-out duration-100 text-3xl font-medium font-quicksand hover:text-defaultBlackV1 active:bg-gray-300"
      >
        Еще модели
      </Link>
    </section>
  );
};