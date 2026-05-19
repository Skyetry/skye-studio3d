import may2 from "../assets/png/may2.png";

export default function AboutUs() {
  return (
    <div className="w-full bg-blackV2">
      <div className="flex flex-col items-center w-full max-w-360 mx-auto px-6 md:px-10 py-10 md:py-20">
        
        <h1 className="font-bold font-quicksand text-4xl md:text-5xl text-white mb-10 md:mb-16">
          О нас
        </h1>
        
        <div className="flex flex-row items-center w-full gap-10 justify-center">
          
          <div className="flex flex-col font-quicksand font-medium text-xl md:text-2xl lg:text-4xl text-white gap-6 md:gap-10 w-full lg:w-2/5 leading-snug">
            <p className="w-full">
              ◦ Skye Studio3D — студия создания 3D-моделей для игр, визуализации и цифровых
              проектов. Мы создаем качественные модели персонажей, объектов и окружения, 
              которые можно использовать в игровых движках, рендерах и веб-проектах.
            </p>
            <p className="w-full">
              ◦ Основной инструмент — Blender, что позволяет создавать оптимизированные 
              и детализированные модели для разных задач.
            </p>
          </div>

          <div className="hidden lg:flex justify-center w-full lg:w-2/5">
            <img 
              src={may2} 
              alt="О нас" 
              className="w-full max-w-112.5 h-auto object-contain"/>
          </div>

        </div>
      </div>
    </div>
  );
}