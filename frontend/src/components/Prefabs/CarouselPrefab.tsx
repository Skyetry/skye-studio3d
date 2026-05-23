import {
  useEffect,
  useRef,
  useState,
} from 'react';

import { Link } from 'react-router-dom';

import ModelCard from '../Buttons/ModelCard';

import leftArrow from '../../assets/png/left.png';
import rightArrow from '../../assets/png/right.png';

import { getModels } from '../../api/modelsApi';

import type { ModelCard as ModelType } from '../../data/info';

export default function CarouselPrefab() {
  const scrollRef = useRef<HTMLDivElement>(null);

  const [randomModels, setRandomModels] = useState<ModelType[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    async function loadModels() {
      try {
        setIsLoading(true);

        const data = await getModels();

        const shuffled = [...data]
          .sort(() => Math.random() - 0.5)
          .slice(0, 12);

        setRandomModels(shuffled);
      } catch (error) {
        console.error(error);
      } finally {
        setIsLoading(false);
      }
    }

    loadModels();
  }, []);

  const scroll = (direction: 'left' | 'right') => {
    if (!scrollRef.current) return;

    scrollRef.current.scrollBy({
      left: direction === 'left' ? -340 : 340,
      behavior: 'smooth',
    });
  };

  return (
    <section className="w-full max-w-360 mx-auto px-5 py-10">
      <div className="flex items-center justify-between mb-8 px-4">
        <h2 className="text-4xl font-bold text-defaultBlackV1 font-quicksand">
          Популярные работы
        </h2>
      </div>

      {isLoading ? (
        <p className="text-2xl text-gray-500 px-4">
          Загрузка...
        </p>
      ) : (
        <div className="relative">
          <button
            type="button"
            onClick={() => scroll('left')}
            className="absolute left-0 top-1/2 -translate-y-1/2 z-30
            w-14 h-14 rounded-2xl bg-white/90 backdrop-blur-md
            shadow-lg flex items-center justify-center
            hover:scale-110 active:scale-95 duration-200 cursor-pointer"
          >
            <img src={leftArrow} alt="назад" className="w-8 h-8 object-contain" />
          </button>

          <div
            ref={scrollRef}
            className="flex gap-6 overflow-x-auto snap-x snap-mandatory
            scroll-smooth py-6 px-16
            [&::-webkit-scrollbar]:hidden
            [-ms-overflow-style:'none']
            [scrollbar-width:'none']"
          >
            {randomModels.map((card) => (
              <Link
                key={card.id}
                to={`/models/${card.id}`}
                className="min-w-55 md:min-w-65 snap-center shrink-0"
              >
                <ModelCard {...card} />
              </Link>
            ))}
          </div>

          <button
            type="button"
            onClick={() => scroll('right')}
            className="absolute right-0 top-1/2 -translate-y-1/2 z-30
            w-14 h-14 rounded-2xl bg-white/90 backdrop-blur-md
            shadow-lg flex items-center justify-center
            hover:scale-110 active:scale-95 duration-200 cursor-pointer"
          >
            <img src={rightArrow} alt="вперед" className="w-8 h-8 object-contain" />
          </button>
        </div>
      )}
    </section>
  );
}