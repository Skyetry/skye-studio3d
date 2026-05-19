interface Props {
    text: string;
    onClick?: () => void;
}

export const Button = ({ text, onClick }: Props) => {
    return (
        <button 
            onClick={onClick}
            className="text-defaultBlackV1 transition-all duration-200 hover:text-RedV1 hover:scale-110 active:scale-120 cursor-pointer"
        >
            {text}
        </button>
    );
};