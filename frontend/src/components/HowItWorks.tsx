import sonic1 from "../assets/png/13-2-sonic-the-hedgehog-png-8 2.png";
import sonic2 from "../assets/png/13-2-sonic-the-hedgehog-png-8 2 copy.png";
import { Link } from "react-router-dom";

export const HowItWorks = () => {
  return (
    <div className="flex flex-col gap-10 max-w-360 mx-auto w-full px-5 md:px-10 font-quicksand text-defaultBlackV1 mb-10">
      <div className="flex flex-col md:flex-row items-center justify-between w-full py-4 gap-4">
        <div className="flex-1 text-center md:text-left">
          <h1 className="font-semibold text-xl md:text-3xl">
            Закажите свою 3D-модель
          </h1>
        </div>

        <div className="shrink-0 text-center">
          <h1 className="font-medium text-xl md:text-3xl">Как это работает</h1>
        </div>
        <div className="flex-1 hidden md:block"></div>
      </div>
      <div className="flex flex-col md:flex-row gap-5 justify-center items-center md:items-stretch">
        <div className="w-full md:w-90 py-5 bg-white filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] rounded-3xl">
          <p className="w-4/5 md:w-65 mx-auto my-auto text-center md:text-left">
            Создадим 3D-модель по вашему описанию, референсам или идее. Подходит
            для игр, рендеров, сайтов и проектов.
          </p>
        </div>
        <div className="w-full md:w-75 py-5 bg-white filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] rounded-3xl">
          <div className="flex flex-col gap-1 w-4/5 md:w-65 mx-auto my-auto">
            <p className="font-bold">1. Опишите задачу</p>
            <p>
              Расскажите, какую модель вы хотите. Можно прикрепить картинки или
              референсы.
            </p>
          </div>
        </div>
        <div className="w-full md:w-75 py-5 bg-white filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] rounded-3xl">
          <div className="flex flex-col gap-1 w-4/5 md:w-65 mx-auto my-auto">
            <p className="font-bold">2. Я оцениваю проект</p>
            <p>Сообщу стоимость и сроки выполнения.</p>
          </div>
        </div>
      </div>

      <div className="flex flex-col md:flex-row gap-5 justify-center items-center md:items-stretch">
        <div className="w-full md:w-75 py-5 bg-white filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] rounded-3xl">
          <div className="flex flex-col gap-1 w-4/5 md:w-65 mx-auto my-auto">
            <p className="font-bold">3. Создание модели</p>
            <p>Модель создаётся в Blender и отправляется вам на проверку.</p>
          </div>
        </div>
        <div className="w-full md:w-75 py-5 bg-white filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] rounded-3xl">
          <div className="flex flex-col gap-1 w-4/5 md:w-65 mx-auto my-auto">
            <p className="font-bold">4. Финальная версия</p>
            <p>После правок вы получаете готовый файл.</p>
          </div>
        </div>

        <div className="flex justify-center items-center shrink-0 active:scale-105 ease-in-out duration-100">
          <Link
            to="/custom-order"
            className="relative group w-60 h-36 bg-RedV1 rounded-[44px] transition-transform cursor-pointer hover:scale-103 ease-in-out duration-300 flex overflow-hidden"
          >
            <p className="absolute left-6 top-1/3 -translate-y-1/2 z-0 text-4xl text-white font-semibold">
              Заказать
            </p>

            <img
              src={sonic1}
              alt="Sonic 1"
              className="relative z-10 pt-2 ml-16 opacity-100 group-hover:opacity-0"
            />

            <img
              src={sonic2}
              alt="Sonic 2"
              className="absolute top-0 left-0 z-10 pt-2 ml-16 opacity-0 group-hover:opacity-100"
            />
          </Link>
        </div>
      </div>
    </div>
  );
};
