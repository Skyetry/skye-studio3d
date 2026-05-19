import flame from "../../assets/png/pngtree-cartoon-fire-flame-flat-icon-vector-element-png-image_6117040.png";

export interface CardProps2 {
  id: number;
  price: number;
  oldPrice?: number;
  title: string;
  imageUrl: string;
  onClick?: () => void;
}

export default function ModelCardV2({
  price,
  oldPrice,
  title,
  imageUrl,
  onClick,
}: CardProps2) {
  return (
    <button onClick={onClick} className="text-left outline-none w-full group">
      <div
        className="relative w-full aspect-3/4 bg-gray-900 rounded-3xl shadow-md overflow-hidden 
        transition-transform hover:scale-105 ease-in-out duration-300 cursor-pointer drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)]"
      >
        <img
          src={imageUrl}
          alt={title}
          className="absolute inset-0 w-full h-full object-cover z-0 transition-transform duration-500 group-hover:scale-110"
        />

        <div className="absolute inset-0 bg-linear-to-t from-black/90 via-black/30 to-transparent z-10" />

        <img
          src={flame}
          alt="Хит продаж"
          className="absolute top-2 right-2 z-30 w-12 h-12 md:w-16 md:h-16 object-contain drop-shadow-md"
        />

        <div className="absolute inset-0 z-20 p-5 flex flex-col justify-end items-center gap-1">
          <div className="flex flex-col items-center leading-tight">
            {oldPrice && (
              <span className="relative text-base md:text-lg text-gray-300 font-light px-1">
                {oldPrice.toLocaleString('ru-RU')}₽
                <span className="absolute left-0 top-[45%] w-full border-b border-red-500 -rotate-12 origin-center scale-x-110 shadow-sm"></span>
              </span>
            )}

            <h1 className="text-2xl md:text-3xl font-bold text-white drop-shadow-md">
              {price.toLocaleString('ru-RU')}₽
            </h1>
          </div>

          <div className="text-sm md:text-base font-medium text-gray-200 font-quicksand text-center leading-tight line-clamp-2">
            {title}
          </div>
        </div>
      </div>
    </button>
  );
}