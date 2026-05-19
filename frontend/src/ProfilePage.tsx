import { Link } from 'react-router-dom';

import ModelCardV3 from './components/Buttons/ModelCardV3';

import avatarImg from '../src/assets/png/z3.png';

import { useAuthStore } from './store/useAuthStore';
import { useCartStore } from './store/useCartStore';
import { useFavoritesStore } from './store/useFavoritesStore';

import type { ModelCard } from './data/info';

export const ProfilePage = () => {
  const user = useAuthStore((state) => state.user);

  const cartItems = useCartStore((state) => state.cart);
  const removeFromCart = useCartStore((state) => state.removeFromCart);

  const favoriteItems = useFavoritesStore((state) => state.favorites);
  const removeFavorite = useFavoritesStore((state) => state.removeFavorite);

  const orderHistory: ModelCard[] = [];

  return (
    <main className="w-full max-w-360 mx-auto px-6 md:px-10 pt-24 pb-24">
      <h1 className="text-5xl font-bold font-quicksand text-center mb-10">
        Профиль
      </h1>

      <section className="bg-white rounded-[40px] shadow-[0_10px_30px_rgba(0,0,0,0.12)] p-8 md:p-10 mb-14">
        <div className="grid grid-cols-1 lg:grid-cols-[260px_1fr] gap-10 items-start">
          <div className="flex flex-col items-center gap-5">
            <div className="w-44 h-44 rounded-full overflow-hidden bg-gray-100 shadow-lg">
              <img
                src={avatarImg}
                alt="Аватар пользователя"
                className="w-full h-full object-cover"
              />
            </div>

            <div className="text-center">
              <h2 className="text-3xl font-bold font-quicksand">
                {user?.name ?? 'Гость'}
              </h2>

              <p className="text-gray-500 text-lg">
                {user?.email ?? 'Вы не вошли в аккаунт'}
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
            <InfoBlock title="Имя" value={user?.name ?? 'Гость'} />
            <InfoBlock title="Почта" value={user?.email ?? 'Нет данных'} />
            <InfoBlock title="Телефон" value="+7 999 123-45-67" />
            <InfoBlock title="Статус" value={user?.role ?? 'guest'} />
          </div>
        </div>
      </section>

      <ProfileModelsSection
        title="История заказов"
        models={orderHistory}
        emptyText="У вас пока нет заказов"
      />

      <ProfileModelsSection
        title="Ваша корзина"
        models={cartItems}
        emptyText="Корзина пустая"
        onRemove={removeFromCart}
      />

      <ProfileModelsSection
        title="Избранное"
        models={favoriteItems}
        emptyText="В избранном пока ничего нет"
        onRemove={removeFavorite}
      />
    </main>
  );
};

type InfoBlockProps = {
  title: string;
  value: string;
};

function InfoBlock({ title, value }: InfoBlockProps) {
  return (
    <div className="bg-gray-100 rounded-3xl px-6 py-5">
      <span className="text-gray-500">{title}</span>
      <p className="text-2xl font-semibold">{value}</p>
    </div>
  );
}

type ProfileModelsSectionProps = {
  title: string;
  models: ModelCard[];
  emptyText: string;
  onRemove?: (id: number) => void;
};

function ProfileModelsSection({
  title,
  models,
  emptyText,
  onRemove,
}: ProfileModelsSectionProps) {
  return (
    <section className="mb-16">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-4xl font-bold font-quicksand">
          {title}
        </h2>
        <span className="text-gray-500 text-xl">
          {models.length} шт.
        </span>
      </div>

      {models.length === 0 ? (
        <div className="bg-gray-100 rounded-[30px] p-10 text-center text-2xl text-gray-500">
          {emptyText}
        </div>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 xl:grid-cols-5 gap-6">
          {models.map((model) => (
            <div key={model.id} className="flex flex-col gap-3">
              <Link to={`/models/${model.id}`}>
                <ModelCardV3 {...model} />
              </Link>

              {onRemove && (
                <button
                  type="button"
                  onClick={() => onRemove(model.id)}
                  className="h-12 rounded-2xl bg-red-500 text-white text-lg font-bold hover:bg-red-600 active:scale-95 duration-200"
                >
                  Удалить
                </button>
              )}
            </div>
          ))}
        </div>
      )}
    </section>
  );
}