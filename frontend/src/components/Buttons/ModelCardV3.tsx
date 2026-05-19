import viewsImg from '../../assets/png/views.png';
import commsImg from '../../assets/png/comms.png';
import favoriteImg from '../../assets/png/favorite.png';

export interface CardProps3 {
  id: number;
  views: number;
  comments: number;
  stars: number;
  price: number;
  title: string;
  imageUrl: string;
  onClick?: () => void;
}

export default function ModelCardV3({ views, comments, stars, price, title, imageUrl, onClick }: CardProps3) {
  return (
    <button onClick={onClick} className="text-left outline-none w-full group">
      <div className="relative w-full aspect-3/4 bg-gray-900 rounded-3xl shadow-md overflow-hidden 
      transition-transform hover:scale-105 ease-in-out duration-300 cursor-pointer drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)]">
        
        <img 
          src={imageUrl} 
          alt={title} 
          className="absolute inset-0 w-full h-full object-cover z-0 transition-transform duration-500 group-hover:scale-110"
        />

        <div className="absolute inset-0 bg-linear-to-t from-black/90 via-black/20 to-transparent z-10" />

        <div className="absolute top-4 left-4 right-4 z-20 flex justify-between">
          <div className="flex gap-3">
            <div className="flex items-center gap-1.5 bg-white/50 backdrop-blur-md px-2.5 py-1 rounded-xl text-defaultBlackV1 text-[10px] md:text-xs border border-white/20 shadow-sm">
              <img src={viewsImg} alt="" className="w-3.5 h-3.5 object-contain brightness-200" />
              <span className="font-medium">{views}</span>
            </div>
            
            <div className="flex items-center gap-1.5 bg-white/50 backdrop-blur-md px-2.5 py-1 rounded-xl text-defaultBlackV1 text-[10px] md:text-xs border border-white/20 shadow-sm mx-1">
              <img src={commsImg} alt="" className="w-3.5 h-3.5 object-contain brightness-200" />
              <span className="font-medium">{comments}</span>
            </div>
          </div>

          <div className="flex items-center gap-1.5 bg-white/50 backdrop-blur-md px-2.5 py-1 rounded-xl text-defaultBlackV1 text-[10px] md:text-xs border border-white/20 shadow-sm">
            <img src={favoriteImg} alt="" className="w-3.5 h-3.5 object-contain brightness-200" />
            <span className="font-medium">{stars}</span>
          </div>
        </div>

        <div className="absolute inset-0 z-20 p-6 flex flex-col justify-end items-center gap-1">
          <h1 className="text-2xl md:text-3xl font-bold text-white drop-shadow-lg">
            {`${price}₽`}
          </h1>
          <div className="text-sm md:text-base font-medium text-gray-200 font-quicksand text-center leading-tight line-clamp-2">
            {title}
          </div>
        </div>
        
      </div>
    </button>
  );
}