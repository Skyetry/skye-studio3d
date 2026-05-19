import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';

import { useCartStore } from '../../store/useCartStore';
import { useAuthStore } from '../../store/useAuthStore';
import { useFavoritesStore } from '../../store/useFavoritesStore';

import {
  getModelById,
  getModelsByCategory,
} from '../../api/modelsApi';

import type { ModelCard } from '../../data/info';

import ModelCardV3 from '../../components/Buttons/ModelCardV3';

type Comment = {
  id: number;
  modelId: number;
  userName: string;
  text: string;
};

export const ModelDetailsPage = () => {
  const { id } = useParams();

  const addToCart = useCartStore((state) => state.addToCart);

  const user = useAuthStore((state) => state.user);
  const isAuth = useAuthStore((state) => state.isAuth);

  const toggleFavorite = useFavoritesStore((state) => state.toggleFavorite);
  const favorites = useFavoritesStore((state) => state.favorites);

  const [model, setModel] = useState<ModelCard | null>(null);
  const [similarModels, setSimilarModels] = useState<ModelCard[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  const [commentText, setCommentText] = useState('');
  const [comments, setComments] = useState<Comment[]>([]);

  useEffect(() => {
    async function loadModel() {
      try {
        setIsLoading(true);

        const data = await getModelById(Number(id));

        if (!data) return;

        setModel(data);

        const similar = await getModelsByCategory(data.category);

        const shuffled = similar
          .filter((item) => item.id !== data.id)
          .sort(() => Math.random() - 0.5);

        setSimilarModels(shuffled.slice(0, 5));
      } catch (error) {
        console.error(error);
      } finally {
        setIsLoading(false);
      }
    }

    loadModel();
  }, [id]);

  const isFavorite = model
    ? favorites.some((item) => item.id === model.id)
    : false;

  const modelComments = model
    ? comments.filter((comment) => comment.modelId === model.id)
    : [];

  const handleAddComment = () => {
    if (!model || !user || !commentText.trim()) return;

    const newComment: Comment = {
      id: Date.now(),
      modelId: model.id,
      userName: user.name,
      text: commentText,
    };

    setComments((prev) => [newComment, ...prev]);
    setCommentText('');
  };

  if (isLoading) {
    return <div className="pt-40 text-center text-4xl">Загрузка...</div>;
  }

  if (!model) {
    return <div className="pt-40 text-center text-4xl">Модель не найдена</div>;
  }

  return (
    <main className="w-full max-w-360 mx-auto px-6 md:px-10 pt-28 pb-20 flex flex-col gap-16">
      <h1 className="text-5xl font-bold font-quicksand">
        Просмотр модели
      </h1>

      <section className="w-full bg-white rounded-[40px] p-8 shadow-[0_10px_30px_rgba(0,0,0,0.12)] grid grid-cols-1 xl:grid-cols-2 gap-10">
        <div className="w-full rounded-[35px] overflow-hidden bg-linear-to-br from-[#1f1f1f] to-[#101010] flex items-center justify-center">
          <img
            src={model.imageUrl}
            alt={model.title}
            className="block w-full h-auto object-contain hover:scale-105 duration-500"
          />
        </div>

        <div className="flex flex-col gap-8">
          <div className="flex flex-col gap-5">
            <div className="flex items-center justify-between flex-wrap gap-4">
              <h2 className="text-5xl font-bold font-quicksand">
                {model.title}
              </h2>

              <div className="flex gap-3 flex-wrap">
                <div className="px-4 py-2 rounded-2xl bg-gray-100 text-xl font-medium">
                  👁 {model.views}
                </div>

                <div className="px-4 py-2 rounded-2xl bg-gray-100 text-xl font-medium">
                  💬 {model.comments + modelComments.length}
                </div>

                <div className="px-4 py-2 rounded-2xl bg-gray-100 text-xl font-medium">
                  ⭐ {model.stars}
                </div>
              </div>
            </div>

            <p className="text-2xl text-gray-700 leading-relaxed">
              High quality 3D model from category:
              <span className="font-bold"> {model.category}</span>
            </p>
          </div>

          <div className="w-full bg-gray-100 rounded-[30px] p-6 flex flex-col md:flex-row items-center justify-between gap-5">
            <div className="flex flex-col">
              <span className="text-gray-500 text-lg">Цена</span>

              {model.isDiscounted && model.discountPrice ? (
                <div className="flex flex-col gap-1">
                  <span className="text-2xl text-gray-400 line-through">
                    {model.price.toLocaleString('ru-RU')}₽
                  </span>

                  <h3 className="text-5xl font-bold text-red-500">
                    {model.discountPrice.toLocaleString('ru-RU')}₽
                  </h3>
                </div>
              ) : (
                <h3 className="text-5xl font-bold">
                  {model.price.toLocaleString('ru-RU')}₽
                </h3>
              )}
            </div>

            <div className="flex flex-col sm:flex-row gap-4">
              <button
                type="button"
                onClick={() => addToCart(model)}
                className="h-16 px-10 rounded-3xl text-2xl font-bold bg-linear-to-r from-pink-500 to-red-500 text-white hover:scale-105 active:scale-95 duration-200 shadow-lg"
              >
                Добавить в корзину
              </button>

              <button
                type="button"
                onClick={() => toggleFavorite(model)}
                className="h-16 px-8 rounded-3xl text-2xl font-bold bg-white hover:bg-gray-200 active:scale-95 duration-200 shadow-lg"
              >
                {isFavorite ? '❤️ В избранном' : '🤍 В избранное'}
              </button>
            </div>
          </div>

          <div className="flex flex-col gap-4">
            <h3 className="text-4xl font-bold">Комментарии</h3>

            {isAuth && user ? (
              <div className="flex flex-col gap-4">
                <textarea
                  value={commentText}
                  onChange={(event) => setCommentText(event.target.value)}
                  placeholder="Напишите комментарий..."
                  className="w-full min-h-32 rounded-[25px] bg-gray-100 p-5 text-xl outline-none resize-none"
                />

                <button
                  type="button"
                  onClick={handleAddComment}
                  className="w-fit px-8 h-14 rounded-3xl bg-black text-white text-xl font-bold hover:bg-gray-800 active:scale-95 duration-200"
                >
                  Отправить
                </button>
              </div>
            ) : (
              <div className="w-full min-h-40 rounded-[30px] bg-gray-100 flex items-center justify-center text-2xl text-gray-500 text-center p-10">
                Ты должен быть зарегистрирован, чтобы оставить комментарий
              </div>
            )}

            <div className="flex flex-col gap-4">
              {modelComments.map((comment) => (
                <div
                  key={comment.id}
                  className="bg-gray-100 rounded-[25px] p-5"
                >
                  <p className="text-xl font-bold">{comment.userName}</p>
                  <p className="text-lg text-gray-700">{comment.text}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>

      <section className="flex flex-col gap-6">
        <h2 className="text-4xl font-bold">Похожее</h2>

        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5 gap-5">
          {similarModels.map((item) => (
            <Link key={item.id} to={`/models/${item.id}`}>
              <ModelCardV3 {...item} />
            </Link>
          ))}
        </div>
      </section>
    </main>
  );
};