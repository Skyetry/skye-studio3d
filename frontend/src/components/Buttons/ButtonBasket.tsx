interface Props {
    text: string;
    bgImage2?: string;
    onClick?: () => void;
}

export const ButtonV3 = ({ text, bgImage2, onClick }: Props) => {
    return (
        <button 
            onClick={onClick}
            className="
                flex items-center justify-center gap-3
                w-30 h-10
                rounded-full
                
                bg-RedV1
                hover:bg-red-600
                text-white font-quicksand font-bold text-2xl
                


                
                filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.5)] 
                transition-all duration-100 
                active:scale-95 cursor-pointer"
        >
            {bgImage2 && <img src={bgImage2} alt="cart" className="w-6 h-6 object-contain" />}
            
            <div className="w-0.75 h-6 bg-white/30 rounded-full" />
            
            <span className="leading-none">{text}</span>
        </button>
    );
};