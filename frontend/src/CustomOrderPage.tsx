import { useState } from 'react';
import { useNavigate } from 'react-router-dom';

import { useAuthStore } from './store/useAuthStore';

import { createCustomOrderRequest } from './api/customOrdersApi';

export const CustomOrderPage = () => {
  const navigate = useNavigate();

  const user = useAuthStore((state) => state.user);

  const [email, setEmail] = useState(
    user?.email ?? ''
  );

  const [region, setRegion] = useState('');

  const [description, setDescription] =
    useState('');

  const [imageName, setImageName] =
    useState('');

  const [cardNumber, setCardNumber] =
    useState('');

  const [date, setDate] = useState('');

  const [code, setCode] = useState('');

  const [message, setMessage] = useState('');

  const [isLoading, setIsLoading] =
    useState(false);

  const handleSubmit = async () => {
    if (
      !email ||
      !region ||
      !description ||
      !cardNumber ||
      !date ||
      !code
    ) {
      setMessage(
        'Заполните все обязательные поля'
      );

      return;
    }

    try {
      setIsLoading(true);

      setMessage('');

      await createCustomOrderRequest(
        email,
        `${region}\n\n${description}`,
        imageName
      );

      setMessage(
        'Заявка отправлена. Я свяжусь с вами для оценки'
      );

      setTimeout(() => {
        navigate('/profile');
      }, 1200);
    } catch (error) {
      setMessage(
        error instanceof Error
          ? error.message
          : 'Ошибка отправки заказа'
      );
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <main className="min-h-screen w-full max-w-360 mx-auto px-6 md:px-10 pt-24 pb-20">
      <div className="flex items-center justify-between mb-12">
        <h1 className="text-5xl font-bold font-quicksand">
          Заказ 3D-модели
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
        <Input
          placeholder="Email"
          value={email}
          onChange={setEmail}
        />

        <Input
          placeholder="Регион"
          value={region}
          onChange={setRegion}
        />

        <textarea
          value={description}
          onChange={(event) =>
            setDescription(
              event.target.value
            )
          }
          placeholder="Опишите вашу модель: стиль, размеры, детали, назначение..."
          className="w-full min-h-40 rounded-3xl bg-gray-100 px-7 py-5 text-2xl outline-none resize-none shadow-inner"
        />

        <label className="w-full h-16 rounded-3xl bg-red-500 text-white text-2xl font-bold flex items-center justify-center cursor-pointer hover:bg-red-600 active:scale-95 duration-200">
          Прикрепить изображение

          <input
            type="file"
            accept="image/*"
            className="hidden"
            onChange={(event) => {
              const file =
                event.target.files?.[0];

              if (file) {
                setImageName(file.name);
              }
            }}
          />
        </label>

        {imageName && (
          <p className="text-gray-500 text-xl">
            Прикреплено: {imageName}
          </p>
        )}

        <div className="h-px bg-gray-200 my-2" />

        <Input
          placeholder="Номер карты"
          value={cardNumber}
          onChange={setCardNumber}
        />

        <div className="grid grid-cols-2 gap-5">
          <Input
            placeholder="ММ/ГГ"
            value={date}
            onChange={setDate}
          />

          <Input
            placeholder="Код"
            value={code}
            onChange={setCode}
          />
        </div>

        <div className="flex flex-col md:flex-row gap-5 items-center justify-between mt-4">
          <div className="w-full md:w-auto bg-gray-100 rounded-3xl px-8 py-4 text-2xl">
            Цена:{' '}
            <span className="font-bold">
              после оценки
            </span>
          </div>

          <button
            type="button"
            onClick={handleSubmit}
            disabled={isLoading}
            className="w-full md:w-72 h-16 rounded-3xl bg-red-500 text-white text-3xl font-bold hover:bg-red-600 active:scale-95 duration-200 disabled:opacity-50"
          >
            {isLoading
              ? 'Отправляем...'
              : 'Отправить'}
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

function Input({
  placeholder,
  value,
  onChange,
}: InputProps) {
  return (
    <input
      value={value}
      onChange={(event) =>
        onChange(event.target.value)
      }
      placeholder={placeholder}
      className="w-full h-16 rounded-3xl bg-gray-100 px-7 text-2xl outline-none shadow-inner"
    />
  );
}