import { useMemo, useState } from 'react';
import type { InputHTMLAttributes } from 'react';
import {
  useNavigate,
  useSearchParams,
} from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { yupResolver } from '@hookform/resolvers/yup';
import * as yup from 'yup';

import { useAuthStore } from './store/useAuthStore';
import { useCartStore } from './store/useCartStore';

import { createOrderRequest } from './api/ordersApi';

type CheckoutFormData = {
  email: string;
  region: string;
  city: string;
  address: string;
  postalIndex: string;
  cardNumber: string;
  cardDate: string;
  cardCvv: string;
  agreement: boolean;
};

const onlyDigits = (value: string) => value.replace(/\D/g, '');

function isValidCardNumber(value: string) {
  const digits = onlyDigits(value);

  if (digits.length !== 16) {
    return false;
  }

  let sum = 0;
  let shouldDouble = false;

  for (let i = digits.length - 1; i >= 0; i--) {
    let digit = Number(digits[i]);

    if (shouldDouble) {
      digit *= 2;

      if (digit > 9) {
        digit -= 9;
      }
    }

    sum += digit;
    shouldDouble = !shouldDouble;
  }

  return sum % 10 === 0;
}

function isValidCardDate(value: string) {
  const match = value.match(/^(0[1-9]|1[0-2])\/\d{2}$/);

  if (!match) {
    return false;
  }

  const [monthString, yearString] = value.split('/');
  const month = Number(monthString);
  const year = Number(`20${yearString}`);

  const now = new Date();
  const currentMonth = now.getMonth() + 1;
  const currentYear = now.getFullYear();

  if (year < currentYear) {
    return false;
  }

  if (year === currentYear && month < currentMonth) {
    return false;
  }

  return true;
}

const checkoutSchema: yup.ObjectSchema<CheckoutFormData> = yup.object({
  email: yup
    .string()
    .required('Введите email')
    .email('Введите корректный email'),

  region: yup
    .string()
    .required('Введите регион')
    .min(2, 'Регион должен быть минимум 2 символа'),

  city: yup
    .string()
    .required('Введите город')
    .min(2, 'Город должен быть минимум 2 символа'),

  address: yup
    .string()
    .required('Введите адрес')
    .min(5, 'Адрес должен быть минимум 5 символов'),

  postalIndex: yup
    .string()
    .required('Введите почтовый индекс')
    .matches(/^\d{5,6}$/, 'Индекс должен содержать 5 или 6 цифр'),

  cardNumber: yup
    .string()
    .required('Введите номер карты')
    .test(
      'card-number',
      'Некорректный номер карты',
      isValidCardNumber
    ),

  cardDate: yup
    .string()
    .required('Введите срок действия карты')
    .test(
      'card-date',
      'Введите срок в формате ММ/ГГ',
      isValidCardDate
    ),

  cardCvv: yup
    .string()
    .required('Введите CVV')
    .matches(/^\d{3}$/, 'CVV должен состоять из 3 цифр'),

  agreement: yup
    .boolean()
    .oneOf([true], 'Нужно согласиться с условиями оплаты')
    .required('Нужно согласиться с условиями оплаты'),
});

export const CheckoutPage = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  const modelId = Number(searchParams.get('modelId'));

  const user = useAuthStore((state) => state.user);

  const cart = useCartStore((state) => state.cart);
  const clearCart = useCartStore((state) => state.clearCart);
  const removeOneFromCart = useCartStore(
    (state) => state.removeOneFromCart
  );

  const [message, setMessage] = useState('');
  const [isSuccess, setIsSuccess] = useState(false);

  const selectedItems = useMemo(() => {
    if (modelId) {
      const foundItem = cart.find(
        (item) => item.id === modelId
      );

      if (!foundItem) return [];

      return [
        {
          ...foundItem,
          quantity: 1,
        },
      ];
    }

    return cart;
  }, [cart, modelId]);

  const orderTotal = selectedItems.reduce(
    (acc, item) => {
      const price =
        item.isDiscounted && item.discountPrice
          ? item.discountPrice
          : item.price;

      return acc + price * item.quantity;
    },
    0
  );

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<CheckoutFormData>({
    resolver: yupResolver(checkoutSchema),
    defaultValues: {
      email: user?.email ?? '',
      region: '',
      city: '',
      address: '',
      postalIndex: '',
      cardNumber: '',
      cardDate: '',
      cardCvv: '',
      agreement: false,
    },
  });

  const onSubmit = async (data: CheckoutFormData) => {
    if (selectedItems.length === 0) {
      setIsSuccess(false);
      setMessage('Товар не найден');
      return;
    }

    try {
      setMessage('');
      setIsSuccess(false);

      // Данные карты не отправляем в backend.
      // Они нужны только для frontend-валидации.
      await createOrderRequest(
        data.email,
        orderTotal,
        selectedItems
      );

      if (modelId) {
        removeOneFromCart(modelId);
      } else {
        clearCart();
        localStorage.removeItem('cart-storage');
      }

      setIsSuccess(true);
      setMessage('Оплата прошла успешно');

      setTimeout(() => {
        navigate('/profile');
      }, 1000);
    } catch (error) {
      setIsSuccess(false);
      setMessage(
        error instanceof Error
          ? error.message
          : 'Ошибка оформления заказа'
      );
    }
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

      <form
        onSubmit={handleSubmit(onSubmit)}
        className="max-w-3xl mx-auto bg-white rounded-[40px] shadow-[0_10px_35px_rgba(0,0,0,0.14)] p-8 md:p-10 flex flex-col gap-6"
      >
        <Field
          placeholder="Email"
          autoComplete="email"
          error={errors.email?.message}
          {...register('email')}
        />

        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
          <Field
            placeholder="Регион"
            error={errors.region?.message}
            {...register('region')}
          />

          <Field
            placeholder="Город"
            error={errors.city?.message}
            {...register('city')}
          />
        </div>

        <Field
          placeholder="Адрес"
          autoComplete="street-address"
          error={errors.address?.message}
          {...register('address')}
        />

        <Field
          placeholder="Почтовый индекс"
          inputMode="numeric"
          error={errors.postalIndex?.message}
          {...register('postalIndex')}
        />

        <div className="h-px bg-gray-200 my-2" />

        <Field
          placeholder="Номер карты"
          inputMode="numeric"
          maxLength={19}
          error={errors.cardNumber?.message}
          {...register('cardNumber')}
        />

        <p className="text-gray-500 text-base -mt-4">
          Для проверки можно использовать тестовый номер: 4242 4242 4242 4242
        </p>

        <div className="grid grid-cols-2 gap-5">
          <Field
            placeholder="ММ/ГГ"
            maxLength={5}
            error={errors.cardDate?.message}
            {...register('cardDate')}
          />

          <Field
            placeholder="CVV"
            type="password"
            inputMode="numeric"
            maxLength={3}
            error={errors.cardCvv?.message}
            {...register('cardCvv')}
          />
        </div>

        <label className="flex items-start gap-3 text-lg cursor-pointer">
          <input
            type="checkbox"
            className="mt-1 w-5 h-5"
            {...register('agreement')}
          />

          <span>
            Я согласен с условиями оплаты и подтверждаю оформление заказа
          </span>
        </label>

        {errors.agreement && (
          <p className="text-red-500 text-base -mt-4">
            {errors.agreement.message}
          </p>
        )}

        <div className="bg-gray-100 rounded-3xl p-5 flex flex-col gap-3">
          <h2 className="text-2xl font-bold">
            Товары к оплате
          </h2>

          {selectedItems.length === 0 && (
            <p className="text-xl text-gray-500">
              Товары не найдены
            </p>
          )}

          {selectedItems.map((item) => {
            const price =
              item.isDiscounted && item.discountPrice
                ? item.discountPrice
                : item.price;

            return (
              <div
                key={item.id}
                className="flex justify-between text-xl gap-4"
              >
                <span>
                  {item.title} × {item.quantity}
                </span>

                <span className="font-bold whitespace-nowrap">
                  {(price * item.quantity).toLocaleString(
                    'ru-RU'
                  )}
                  ₽
                </span>
              </div>
            );
          })}
        </div>

        <div className="flex flex-col md:flex-row gap-5 items-center justify-between mt-4">
          <div className="w-full md:w-auto bg-gray-100 rounded-3xl px-8 py-4 text-3xl">
            Цена:{' '}
            <span className="font-bold">
              {orderTotal.toLocaleString('ru-RU')}₽
            </span>
          </div>

          <button
            type="submit"
            disabled={isSubmitting}
            className="w-full md:w-72 h-16 rounded-3xl bg-red-500 text-white text-3xl font-bold hover:bg-red-600 active:scale-95 duration-200 disabled:opacity-50"
          >
            {isSubmitting ? 'Оформляем...' : 'Оформить'}
          </button>
        </div>

        {message && (
          <p
            className={`text-center text-xl font-semibold ${
              isSuccess ? 'text-green-600' : 'text-red-500'
            }`}
          >
            {message}
          </p>
        )}
      </form>
    </main>
  );
};

type FieldProps = InputHTMLAttributes<HTMLInputElement> & {
  error?: string;
};

function Field({ error, className = '', ...props }: FieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <input
        {...props}
        className={`w-full h-16 rounded-3xl bg-gray-100 px-7 text-2xl outline-none shadow-inner ${className}`}
      />

      {error && (
        <p className="text-red-500 text-base px-2">
          {error}
        </p>
      )}
    </div>
  );
}