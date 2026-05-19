interface Props {
    text: string;
    onClick?: () => void;
}

export const ButtonV2 = ({ text, onClick }: Props) => {
    return (
        <button 
            onClick={onClick}
            className="
                flex items-center justify-center
                w-30 h-10
                
                bg-white
                rounded-full 
                
                text-defaultBlackV1 font-quicksand font-bold text-xl
                
                hover:brightness-90
                hover:opacity-95
                
                filter drop-shadow-[0_10px_20px_rgba(0,0,0,0.3)] 
                hover:drop-shadow-[0_15px_25px_rgba(0,0,0,0.4)] 
                transition-all duration-100 
                active:scale-95 cursor-pointer"
        >
            {text}
        </button>
    );
};