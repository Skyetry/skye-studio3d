import { useState, useEffect, useRef } from 'react';
import { Button } from "./Buttons/ButtonNoBackground";
import { ButtonV3 } from "./Buttons/ButtonBasket";
import ellips from "../assets/png/Ellipse 1.png";
import shop from "../assets/png/Vector.png";
import { Link } from 'react-router-dom';

import { useCartStore } from '../store/useCartStore';


const CATEGORIES = [
    { name: "Персонажи", width: 125, link: "/characters" },
    { name: "Архитектуры", width: 145, link: "/architectures" },
    { name: "Предметы", width: 115, link: "/items" },
    { name: "Локации", width: 100, link: "/locations" },
    { name: "Транспорт", width: 120, link: "/transport" }
];

export const HeaderCategories = () => {
    const containerRef = useRef<HTMLDivElement>(null);
    const [visibleCount, setVisibleCount] = useState(CATEGORIES.length);
    const [isDropdownOpen, setIsDropdownOpen] = useState(false);
    const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false);

    useEffect(() => {
        const calculateFit = () => {
            if (!containerRef.current) return;
            
            let availableWidth = containerRef.current.offsetWidth;
            
            const reserveSpace = 170; 
            
            const totalWidth = CATEGORIES.reduce((acc, cat) => acc + cat.width, 0);
            if (availableWidth >= totalWidth + 100) { 
                setVisibleCount(CATEGORIES.length);
                setIsDropdownOpen(false);
                return;
            }

            availableWidth -= reserveSpace;
            
            let count = 0;
            for (let i = 0; i < CATEGORIES.length; i++) {
                if (availableWidth >= CATEGORIES[i].width) {
                    availableWidth -= CATEGORIES[i].width;
                    count++;
                } else {
                    break;
                }
            }
            
            setVisibleCount(Math.max(0, count));
        };

        const observer = new ResizeObserver(calculateFit);
        if (containerRef.current) observer.observe(containerRef.current);
        
        return () => observer.disconnect();
    }, []);
    const cartCount = useCartStore((state) =>
  state.cart.reduce((acc, item) => acc + item.quantity, 0)
);

    const visibleCategories = CATEGORIES.slice(0, visibleCount);
    const hiddenCategories = CATEGORIES.slice(visibleCount);

    return (
        <div className="flex flex-row w-full items-center font-normal leading-none gap-4 relative">
            
            <button 
                onClick={() => setIsMobileMenuOpen(!isMobileMenuOpen)}
                className="flex sm:hidden flex-col gap-1.5 p-2 shrink-0 cursor-pointer z-50 relative">

                <div className={`w-7 h-1 bg-black rounded-full transition-all ${isMobileMenuOpen ? 'rotate-45 translate-y-2.5' : ''}`}></div>
                <div className={`w-7 h-1 bg-black rounded-full transition-all ${isMobileMenuOpen ? 'opacity-0' : ''}`}></div>
                <div className={`w-7 h-1 bg-black rounded-full transition-all ${isMobileMenuOpen ? '-rotate-45 -translate-y-2.5' : ''}`}></div>
            </button>

            {isMobileMenuOpen && (
                <>
                    <div className="fixed inset-0 z-40 sm:hidden" onClick={() => setIsMobileMenuOpen(false)} />
                    <div className="absolute top-full left-0 mt-4 w-55 bg-white shadow-xl rounded-2xl p-5 flex flex-col gap-4 border border-gray-100 z-50 animate-in fade-in slide-in-from-top-2 sm:hidden">
                        {CATEGORIES.map((cat, index) => (
                            <div key={index} onClick={() => setIsMobileMenuOpen(false)} className="hover:text-RedV1 transition-colors cursor-pointer">
                                <Link to={cat.link}>
                                    <Button text={cat.name} />
                                </Link>
                            </div>
                        ))}
                        <div className="w-full h-px bg-gray-200 my-1"></div>
                        <div onClick={() => setIsMobileMenuOpen(false)} className="hover:text-RedV1 transition-colors cursor-pointer flex items-center gap-2">
                             <img src={ellips} className="w-1.5 h-1.5" alt="dot" />
                             <Link to='discounts'>
                                <Button text="Акции" />
                             </Link>
                        </div>
                    </div>
                </>)}

            <nav ref={containerRef} 
                className="hidden sm:flex flex-row items-center gap-3 lg:gap-5 flex-1 relative">
                {visibleCategories.map((cat, index) => (
                    <div key={index} className="shrink-0">
                        <Link to={cat.link}>
                            <Button text={cat.name} />
                        </Link>
                    </div>
                ))}

                {hiddenCategories.length > 0 && (
                    <div className="relative shrink-0">
                        <button 
                            onClick={() => setIsDropdownOpen(!isDropdownOpen)}
                            className="bg-white px-5 py-2 rounded-full shadow-[0_2px_10px_rgba(0,0,0,0.08)] text-xs font-bold hover:scale-105 transition-transform cursor-pointer">
                            ЕЩЕ
                        </button>

                        {isDropdownOpen && (
                            <>
                                <div className="fixed inset-0 z-40" onClick={() => setIsDropdownOpen(false)} />
                                <div className="absolute top-full left-0 mt-4 bg-white shadow-xl rounded-2xl p-5 flex flex-col gap-4 min-w-45 border border-gray-100 z-50 animate-in fade-in slide-in-from-top-2">
                                    {hiddenCategories.map((cat, index) => (
                                        <div 
                                            key={index} 
                                            onClick={() => setIsDropdownOpen(false)} 
                                            className="hover:text-RedV1 transition-colors cursor-pointer">
                                            <Link to={cat.link}>
                                                <Button text={cat.name} />
                                            </Link>
                                        </div>
                                    ))}
                                </div>
                            </>
                        )}
                    </div>
                )}

                <img src={ellips} className="w-1.5 h-1.5 mx-1 shrink-0" alt="dot" />
                <div className="shrink-0">
                    <Link to='discounts'>
                        <Button text="Акции" />
                    </Link>
                </div>
            </nav>

            <div className="flex shrink-0 ml-auto md:ml-6 lg:ml-10">
                <Link to="/cart">
                    <ButtonV3 text={String(cartCount)} bgImage2={shop} />
                </Link>
            </div>
            
        </div>
    );
};