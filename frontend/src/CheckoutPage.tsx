import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

import { useCartStore } from './store/useCartStore';
import { useOrderStore } from './store/useOrderStore';

export const CheckoutPage = () => {
  const navigate = useNavigate();

  const cart = useCartStore((state) => state.cart);
  const totalPrice = useCartStore((state) => state.totalPrice);
  const clearCart = useCartStore((state) => state.clearCart);

  const addOrder = useOrderStore((state) => state.addOrder);

  const [email, setEmail] = useState('');
  const [region, setRegion] = useState('');
  const [city, setCity] = useState('');
  const [address, setAddress] = useState('');
  const [index, setIndex] = useState('');
  const [cardNumber, setCardNumber] = useState('');
  const [date, setDate] = useState('');
  const [code, setCode] = useState('');
  const [message, setMessage] = useState('');

  const handleSubmit = () => {
    if (!email || !region || !city || !address || !index || !cardNumber || !date || !code) {
      setMessage('Заполните все поля');
      return;
    }

    if (cart.length === 0) {
      setMessage('Корзина пустая');
      return;
    }

    addOrder({
      id: Date.now(),
      email,
      region,
      city,
      address,
      index,
      items: cart,
      totalPrice: totalPrice(),
      createdAt: new Date().toLocaleString('ru-RU'),
      status: 'success',
    });

    clearCart();
    setMessage('Оплата прошла успешно');

    setTimeout(() => {
      navigate('/profile');
    }, 1000);
  };

  return (
    <main className="min-h-screen w-full max-w-360 mx-auto px-6 md:px-10 pt-24 pb-20">
      <div className="flex items-center justify-between mb-12">
        <h1 className="text-5xl font-bold font-quicksand">
          Оформление заказа
        </h1>

        <button
          type="button"
          onClick={() => navigate(-1)}
          className="w-14 h-14 rounded-full bg-gray-100 text-4xl flex items-center justify-center hover:bg-gray-200"
        >
          ×
        </button>
      </div>

      <section className="max-w-3xl mx-auto bg-white rounded-[40px] shadow-[0_10px_35px_rgba(0,0,0,0.14)] p-8 md:p-10 flex flex-col gap-6">
        <Input placeholder="Email" value={email} onChange={setEmail} />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <Input placeholder="Регион" value={region} onChange={setRegion} />
          <Input placeholder="Город" value={city} onChange={setCity} />
        </div>

        <Input placeholder="Адрес" value={address} onChange={setAddress} />
        <Input placeholder="Почтовый индекс" value={index} onChange={setIndex} />

        <div className="h-px bg-gray-200 my-2" />

        <Input placeholder="Номер карты" value={cardNumber} onChange={setCardNumber} />

        <div className="grid grid-cols-2 gap-5">
          <Input placeholder="ММ/ГГ" value={date} onChange={setDate} />
          <Input placeholder="Код" value={code} onChange={setCode} />
        </div>

        <div className="flex flex-col md:flex-row gap-5 items-center justify-between mt-4">
          <div className="w-full md:w-auto bg-gray-100 rounded-3xl px-8 py-4 text-3xl">
            Цена:{' '}
            <span className="font-bold">
              {totalPrice().toLocaleString('ru-RU')}₽
            </span>
          </div>

          <button
            type="button"
            onClick={handleSubmit}
            className="w-full md:w-72 h-16 rounded-3xl bg-red-500 text-white text-3xl font-bold hover:bg-red-600 active:scale-95 duration-200"
          >
            Оформить
          </button>
        </div>

        {message && (
          <p className="text-center text-xl font-semibold text-red-500">
            {message}
          </p>
        )}
      </section>
    </main>
  );
};

type InputProps = {
  placeholder: string;
  value: string;
  onChange: (value: string) => void;
};

function Input({ placeholder, value, onChange }: InputProps) {
  return (
    <input
      value={value}
      onChange={(event) => onChange(event.target.value)}
      placeholder={placeholder}
      className="w-full h-16 rounded-3xl bg-gray-100 px-7 text-2xl outline-none shadow-inner"
    />
  );
}