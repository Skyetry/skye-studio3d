import { Link } from 'react-router-dom';

import ModelCardV3 from './components/Buttons/ModelCardV3';

import { useAuthStore } from './store/useAuthStore';
import { useCartStore } from './store/useCartStore';
import { useFavoritesStore } from './store/useFavoritesStore';

import type { ModelCard } from './data/info';

import { useEffect, useState } from 'react';

import {
  getOrdersByEmail,
  type Order,
} from './api/ordersApi';

import {
  getCustomOrdersByEmail,
  type CustomOrder,
} from './api/customOrdersApi';

const avatarImg = '/images/z3.png';

export const ProfilePage = () => {
  const [orderHistory, setOrderHistory] =
    useState<Order[]>([]);

  const [customOrders, setCustomOrders] =
    useState<CustomOrder[]>([]);

  const user = useAuthStore(
    (state) => state.user
  );

  const cartItems = useCartStore(
    (state) => state.cart
  );

  const removeFromCart = useCartStore(
    (state) => state.removeFromCart
  );

  const favoriteItems = useFavoritesStore(
    (state) => state.favorites
  );

  const removeFavorite =
    useFavoritesStore(
      (state) => state.removeFavorite
    );

  useEffect(() => {
    async function loadOrders() {
      if (!user?.email) return;

      const data = await getOrdersByEmail(
        user.email
      );

      setOrderHistory(data);
    }

    loadOrders();
  }, [user?.email]);

  useEffect(() => {
    async function loadCustomOrders() {
      if (!user?.email) return;

      const data =
        await getCustomOrdersByEmail(
          user.email
        );

      setCustomOrders(data);
    }

    loadCustomOrders();
  }, [user?.email]);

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
                {user?.email ??
                  'Вы не вошли в аккаунт'}
              </p>
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
            <InfoBlock
              title="Имя"
              value={user?.name ?? 'Гость'}
            />

            <InfoBlock
              title="Почта"
              value={
                user?.email ?? 'Нет данных'
              }
            />

            <InfoBlock
              title="Телефон"
              value="+7 999 123-45-67"
            />

            <InfoBlock
              title="Статус"
              value={user?.role ?? 'guest'}
            />
          </div>
        </div>
      </section>

      <OrderHistorySection
        orders={orderHistory}
      />

      <CustomOrdersSection
        orders={customOrders}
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

type OrderHistorySectionProps = {
  orders: Order[];
};

function OrderHistorySection({
  orders,
}: OrderHistorySectionProps) {
  return (
    <section className="mb-16">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-4xl font-bold font-quicksand">
          История заказов
        </h2>

        <span className="text-gray-500 text-xl">
          {orders.length} шт.
        </span>
      </div>

      {orders.length === 0 ? (
        <div className="bg-gray-100 rounded-[30px] p-10 text-center text-2xl text-gray-500">
          У вас пока нет заказов
        </div>
      ) : (
        <div className="flex flex-col gap-6">
          {orders.map((order) => (
            <div
              key={order.id}
              className="bg-white rounded-[30px] shadow-[0_10px_25px_rgba(0,0,0,0.1)] p-6 flex flex-col gap-5"
            >
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="text-2xl font-bold">
                    Заказ #{order.id}
                  </h3>

                  <p className="text-gray-500 text-xl">
                    Статус: {order.status}
                  </p>
                </div>

                <p className="text-3xl font-bold text-red-500">
                  {order.totalPrice.toLocaleString(
                    'ru-RU'
                  )}
                  ₽
                </p>
              </div>

              <div className="flex flex-col gap-4">
                {order.items?.map((item) => (
                  <div
                    key={item.id}
                    className="flex items-center gap-5 bg-gray-100 rounded-3xl p-4"
                  >
                    <img
                      src={item.imageUrl}
                      alt={item.title}
                      className="w-24 h-28 object-cover rounded-2xl"
                    />

                    <div className="flex-1">
                      <h4 className="text-2xl font-bold">
                        {item.title}
                      </h4>

                      <p className="text-gray-500 text-lg">
                        Количество:{' '}
                        {item.quantity}
                      </p>
                    </div>

                    <p className="text-2xl font-bold">
                      {(
                        item.price *
                        item.quantity
                      ).toLocaleString(
                        'ru-RU'
                      )}
                      ₽
                    </p>
                  </div>
                ))}
              </div>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}

type CustomOrdersSectionProps = {
  orders: CustomOrder[];
};

function CustomOrdersSection({
  orders,
}: CustomOrdersSectionProps) {
  return (
    <section className="mb-16">
      <div className="flex items-center justify-between mb-6">
        <h2 className="text-4xl font-bold font-quicksand">
          Заказы на создание моделей
        </h2>

        <span className="text-gray-500 text-xl">
          {orders.length} шт.
        </span>
      </div>

      {orders.length === 0 ? (
        <div className="bg-gray-100 rounded-[30px] p-10 text-center text-2xl text-gray-500">
          У вас пока нет заявок на создание
          модели
        </div>
      ) : (
        <div className="flex flex-col gap-5">
          {orders.map((order) => (
            <div
              key={order.id}
              className="bg-white rounded-[30px] shadow-[0_10px_25px_rgba(0,0,0,0.1)] p-6 flex flex-col gap-4"
            >
              <div className="flex items-center justify-between">
                <div>
                  <h3 className="text-2xl font-bold">
                    Заявка #{order.id}
                  </h3>

                  <p className="text-gray-500 text-xl">
                    Статус: {order.status}
                  </p>
                </div>

                <span className="px-5 py-2 rounded-2xl bg-yellow-100 text-yellow-700 text-lg font-bold">
                  Ожидает оценки
                </span>
              </div>

              <div className="bg-gray-100 rounded-3xl p-5">
                <p className="text-gray-500 text-lg mb-2">
                  Описание
                </p>

                <p className="text-xl leading-relaxed whitespace-pre-line">
                  {order.description}
                </p>
              </div>

              {order.imageUrl && (
                <p className="text-gray-500 text-lg">
                  Референс:{' '}
                  {order.imageUrl}
                </p>
              )}
            </div>
          ))}
        </div>
      )}
    </section>
  );
}

type InfoBlockProps = {
  title: string;
  value: string;
};

function InfoBlock({
  title,
  value,
}: InfoBlockProps) {
  return (
    <div className="bg-gray-100 rounded-3xl px-6 py-5">
      <span className="text-gray-500">
        {title}
      </span>

      <p className="text-2xl font-semibold">
        {value}
      </p>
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
            <div
              key={model.id}
              className="flex flex-col gap-3"
            >
              <Link
                to={`/models/${model.id}`}
              >
                <ModelCardV3 {...model} />
              </Link>
              {onRemove && (
                <button
                  type="button"
                  onClick={() =>
                    onRemove(model.id)
                  }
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