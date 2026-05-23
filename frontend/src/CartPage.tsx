import { Link } from "react-router-dom";

import { useCartStore } from "./store/useCartStore";

export const CartPage = () => {
  const cart = useCartStore((state) => state.cart);

  const addToCart = useCartStore((state) => state.addToCart);

  const decreaseQuantity = useCartStore((state) => state.decreaseQuantity);

  const removeFromCart = useCartStore((state) => state.removeFromCart);

  const clearCart = useCartStore((state) => state.clearCart);

  const totalPrice = useCartStore((state) => state.totalPrice);

  if (cart.length === 0) {
    return (
      <main className="w-full max-w-360 mx-auto px-6 md:px-10 pt-28 pb-20 min-h-screen">
        <h1 className="text-5xl font-bold font-quicksand mb-8">Корзина</h1>

        <div className="bg-gray-100 rounded-[35px] p-10 text-2xl text-gray-500">
          Корзина пустая
        </div>
      </main>
    );
  }

  return (
    <main className="w-full max-w-360 mx-auto px-6 md:px-10 pt-28 pb-20 min-h-screen">
      <div className="flex items-center justify-between mb-10">
        <h1 className="text-5xl font-bold font-quicksand">Корзина</h1>

        <button
          type="button"
          onClick={() => {
            clearCart();

            localStorage.removeItem("cart-storage");
          }}
          className="px-6 py-3 rounded-3xl bg-red-500 text-white text-xl font-bold hover:bg-red-600 active:scale-95 duration-200"
        >
          Очистить
        </button>
      </div>

      <div className="flex flex-col gap-6">
        {cart.map((item) => {
          const finalPrice =
            item.isDiscounted && item.discountPrice
              ? item.discountPrice
              : item.price;

          return (
            <div
              key={item.id}
              className="bg-white rounded-[35px] shadow-[0_10px_30px_rgba(0,0,0,0.12)] p-5 flex flex-col md:flex-row gap-6 items-center"
            >
              <Link to={`/models/${item.id}`}>
                <img
                  src={item.imageUrl}
                  alt={item.title}
                  className="w-44 h-56 object-cover rounded-3xl"
                  onError={(e) => {
                    e.currentTarget.src = "/images/z1.png";
                  }}
                />
              </Link>

              <div className="flex-1">
                <h2 className="text-3xl font-bold font-quicksand">
                  {item.title}
                </h2>

                <p className="text-gray-500 text-xl">{item.category}</p>

                <p className="text-3xl font-bold mt-3">
                  {finalPrice.toLocaleString("ru-RU")}₽
                </p>

                <Link
                  to={`/checkout?modelId=${item.id}`}
                  className="mt-4 h-16 px-10 rounded-3xl bg-red-500 text-white text-2xl font-bold flex items-center justify-center hover:bg-red-600 active:scale-95 duration-200 w-fit"
                >
                  Купить этот товар
                </Link>
              </div>

              <div className="flex items-center gap-4">
                <button
                  type="button"
                  onClick={() => decreaseQuantity(item.id)}
                  className="w-12 h-12 rounded-2xl bg-gray-100 text-3xl font-bold"
                >
                  -
                </button>

                <span className="text-3xl font-bold">{item.quantity}</span>

                <button
                  type="button"
                  onClick={() => addToCart(item)}
                  className="w-12 h-12 rounded-2xl bg-gray-100 text-3xl font-bold"
                >
                  +
                </button>
              </div>

              <button
                type="button"
                onClick={() => removeFromCart(item.id)}
                className="px-6 py-3 rounded-3xl bg-black text-white text-xl font-bold hover:bg-gray-800 active:scale-95 duration-200"
              >
                Удалить
              </button>
            </div>
          );
        })}
      </div>

      <div className="mt-10 bg-gray-100 rounded-[35px] p-8 flex items-center justify-between">
        <h2 className="text-4xl font-bold">Итого:</h2>

        <p className="text-5xl font-bold text-red-500">
          {totalPrice().toLocaleString("ru-RU")}₽
        </p>
      </div>
    </main>
  );
};
