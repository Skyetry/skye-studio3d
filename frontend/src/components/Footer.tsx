import { Button } from "./Buttons/ButtonNoBackground2";

export const Footer = () => {
  return (
    <footer className="w-full bg-blackV2 text-white font-quicksand pt-16 pb-8">
      <div className="max-w-360 mx-auto w-full px-6 md:px-10 text-2xl">
        
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-10 lg:gap-6 px-15">
          

          <div className="flex flex-col gap-6 justify-center items-center">
            <h2 className="font-bold text-3xl">Skye Studio3D</h2>
            <p className="leading-relaxed max-w-sm">
              Создание 3D-моделей для игр, <br className="hidden lg:block" />
              визуализации и проектов. <br className="hidden lg:block" />
              Работаем с персонажами, <br className="hidden lg:block" />
              окружением и props.
            </p>
          </div>

          <div className="flex flex-col gap-5 justify-center items-center">
            <h2 className="font-bold text-3xl">Соц. сети</h2>
            <div className="flex flex-col gap-3">
              <Button text="Discord" />
              <Button text="Telegram" />
              <Button text="Youtube" />
            </div>
          </div>

          <div className="flex flex-col gap-5 justify-center items-center">
            <h2 className="font-bold text-3xl">Платформы</h2>
            <div className="flex flex-col gap-3">
              <Button text="ArtStation" />
              <Button text="Itch.io" />
              <Button text="Sketchfab" />
            </div>
          </div>

        </div>

        <div className="w-full h-px bg-white/10 my-8"></div>

        <div className="">
          <p>© 2026 Skye Studio3D. All rights reserved.</p>
        </div>
        
      </div>
    </footer>
  );
};