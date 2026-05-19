import card1Img from "../assets/png/z1.png"
import card2Img from "../assets/png/z2.png"
import card3Img from "../assets/png/z3.png"
import card4Img from "../assets/png/z4.png"
import card5Img from "../assets/png/z5.png"
import card6Img from "../assets/png/card1.png"
import card7Img from "../assets/png/card2.png"
import card8Img from "../assets/png/card3.png"
import card9Img from "../assets/png/card4.png"
import card10Img from "../assets/png/card5.png"
import card11Img from "../assets/png/card6.png"
import card12Img from "../assets/png/card7.png"
import card13Img from "../assets/png/card8.png"
import card14Img from "../assets/png/card9.png"
import card15Img from "../assets/png/card10.png"
import card16Img from "../assets/png/card11.png"
import card17Img from "../assets/png/card12.png"
import card18Img from "../assets/png/card13.png"
import card19Img from "../assets/png/card14.png"
import card20Img from "../assets/png/card15.png"
import card21Img from "../assets/png/card16.png"
import card22Img from "../assets/png/card17.png"
import card23Img from "../assets/png/card18.png"
import card24Img from "../assets/png/card19.png"
import card25Img from "../assets/png/card20.png"
import card26Img from "../assets/png/card21.png"
import card27Img from "../assets/png/card22.png"
import card28Img from "../assets/png/card23.png"
import card29Img from "../assets/png/card24.png"
import card30Img from "../assets/png/card25.png"
import card31Img from "../assets/png/card26.png"
import card32Img from "../assets/png/card27.png"
import card33Img from "../assets/png/card28.png"
import card34Img from "../assets/png/card29.png"
import card35Img from "../assets/png/card30.png"
import card36Img from "../assets/png/card31.png"
import card37Img from "../assets/png/card32.png"
import card38Img from "../assets/png/card33.png"
import card39Img from "../assets/png/card34.png"
import card40Img from "../assets/png/card35.png"
import card41Img from "../assets/png/card36.png"
import card42Img from "../assets/png/card37.png"
import card43Img from "../assets/png/card38.png"
import card44Img from "../assets/png/card39.png"
import card45Img from "../assets/png/card40.png"
import card46Img from "../assets/png/card41.png"
import card47Img from "../assets/png/card42.png"
import card48Img from "../assets/png/card43.png"
import card49Img from "../assets/png/card44.png"
import card50Img from "../assets/png/card45.png"
import card51Img from "../assets/png/card46.png"
import card52Img from "../assets/png/card47.png"
import card53Img from "../assets/png/card48.png"
import card54Img from "../assets/png/v1.png"

export type ModelCategory =
  | 'characters'
  | 'architectures'
  | 'items'
  | 'locations'
  | 'transport';

export type ModelCard = {
  id: number;

  title: string;

  imageUrl: string;

  category: ModelCategory;

  price: number;

  isDiscounted?: boolean;

  discountPrice?: number;

  views: number;

  comments: number;

  stars: number;
};

export const models: ModelCard[] = [
  {
    id: 1,
    views: 23,
    comments: 8,
    stars: 6,
    price: 13999,
    title: 'Magic girl',
    imageUrl: card1Img,
    category: 'characters',
  },
  {
    id: 2,
    views: 98,
    comments: 32,
    stars: 4,

    price: 8999,

    isDiscounted: true,
    discountPrice: 5999,

    title: 'Ice',
    imageUrl: card2Img,
    category: 'characters',
  },
  {
    id: 3,
    views: 31,
    comments: 12,
    stars: 9,
    price: 4999,
    title: 'Shadow sonic',
    imageUrl: card3Img,
    category: 'characters',
  },
  {
    id: 4,
    views: 21,
    comments: 15,
    stars: 12,
    price: 4999,
    title: 'Shinobi',
    imageUrl: card4Img,
    category: 'characters',
  },
  {
    id: 5,
    views: 56,
    comments: 25,
    stars: 18,
    price: 4999,
    title: 'Sand',
    imageUrl: card5Img,
    category: 'characters',
  },
  {
    id: 6,
    views: 23,
    comments: 8,
    stars: 6,
    price: 13999,
    title: 'Military girl',
    imageUrl: card6Img,
    category: 'characters',
  },
  {
    id: 7,
    views: 98,
    comments: 32,
    stars: 4,
    price: 8999,
    title: 'Makima',
    imageUrl: card7Img,
    category: 'characters',
  },
  {
    id: 8,
    views: 31,
    comments: 12,
    stars: 9,
    price: 4999,

    isDiscounted: true,
    discountPrice: 2999,

    title: 'Foxy',
    imageUrl: card8Img,
    category: 'characters',
  },
  {
    id: 9,
    views: 21,
    comments: 15,
    stars: 12,
    price: 4999,
    title: 'Reze',
    imageUrl: card9Img,
    category: 'characters',
  },
  {
    id: 10,
    views: 56,
    comments: 25,
    stars: 18,
    price: 4999,
    title: 'Fast car',
    imageUrl: card10Img,
    category: 'transport',
  },
  {
    id: 11,
    views: 76,
    comments: 18,
    stars: 14,
    price: 6999,
    title: 'Island',
    imageUrl: card11Img,
    category: 'locations',
  },
  {
    id: 12,
    views: 43,
    comments: 11,
    stars: 7,
    price: 7999,
    title: 'Forest girl',
    imageUrl: card12Img,
    category: 'characters',
  },
  {
    id: 13,
    views: 88,
    comments: 19,
    stars: 15,
    price: 5999,
    title: 'Funny girl',
    imageUrl: card13Img,
    category: 'characters',
  },
  {
    id: 14,
    views: 67,
    comments: 14,
    stars: 10,
    price: 6499,

    isDiscounted: true,
    discountPrice: 7999,

    title: 'Skate boy',
    imageUrl: card14Img,
    category: 'characters',
  },
  {
    id: 15,
    views: 120,
    comments: 33,
    stars: 21,
    price: 9999,
    title: 'Dark location',
    imageUrl: card15Img,
    category: 'architectures',
  },
  {
    id: 16,
    views: 54,
    comments: 16,
    stars: 8,
    price: 4999,
    title: 'Fnaf',
    imageUrl: card16Img,
    category: 'characters',
  },
  {
    id: 17,
    views: 130,
    comments: 41,
    stars: 25,
    price: 11999,
    title: 'Spy x family',
    imageUrl: card17Img,
    category: 'characters',
  },
  {
    id: 18,
    views: 99,
    comments: 28,
    stars: 17,
    price: 14999,
    title: 'Architecture',
    imageUrl: card18Img,
    category: 'architectures',
  },
  {
    id: 19,
    views: 71,
    comments: 13,
    stars: 11,
    price: 5999,
    title: 'Best place',
    imageUrl: card19Img,
    category: 'locations',
  },
  {
    id: 20,
    views: 62,
    comments: 17,
    stars: 13,
    price: 7999,

    isDiscounted: true,
    discountPrice: 5999,

    title: 'Wall', 
    imageUrl: card20Img,
    category: 'architectures',
  },
  {
    id: 21,
    views: 84,
    comments: 22,
    stars: 16,
    price: 6999,
    title: 'Forest',
    imageUrl: card21Img,
    category: 'locations',
  },
  {
    id: 22,
    views: 91,
    comments: 27,
    stars: 19,
    price: 10999,
    title: 'Archs',
    imageUrl: card22Img,
    category: 'architectures',
  },
  {
    id: 23,
    views: 45,
    comments: 9,
    stars: 5,
    price: 3999,
    title: 'Japan place',
    imageUrl: card23Img,
    category: 'architectures',
  },
  {
    id: 24,
    views: 73,
    comments: 20,
    stars: 14,
    price: 5999,
    title: 'Garage',
    imageUrl: card24Img,
    category: 'architectures',
  },
  {
    id: 25,
    views: 112,
    comments: 36,
    stars: 22,
    price: 12999,
    title: 'Old museum',
    imageUrl: card25Img,
    category: 'architectures',
  },
  {
    id: 26,
    views: 58,
    comments: 15,
    stars: 9,
    price: 7499,
    title: 'Sphere1',
    imageUrl: card26Img,
    category: 'items',
  },
  {
    id: 27,
    views: 64,
    comments: 18,
    stars: 12,
    price: 499,

    isDiscounted: true,
    discountPrice: 299,

    title: 'Circle',
    imageUrl: card27Img,
    category: 'items',
  },
  {
    id: 28,
    views: 39,
    comments: 7,
    stars: 4,
    price: 2999,
    title: 'Part1',
    imageUrl: card28Img,
    category: 'items',
  },
  {
    id: 29,
    views: 101,
    comments: 29,
    stars: 20,
    price: 8999,

    isDiscounted: true,
    discountPrice: 6999,

    title: 'Car part1',
    imageUrl: card29Img,
    category: 'items',
  },
  {
    id: 30,
    views: 77,
    comments: 21,
    stars: 15,
    price: 7999,
    title: 'Trash1',
    imageUrl: card30Img,
    category: 'items',
  },
  {
    id: 31,
    views: 86,
    comments: 23,
    stars: 18,
    price: 1999,

    isDiscounted: true,
    discountPrice: 999,

    title: 'Trash cans',
    imageUrl: card31Img,
    category: 'items',
  },
  {
    id: 32,
    views: 52,
    comments: 10,
    stars: 6,
    price: 4999,
    title: 'Rock',
    imageUrl: card32Img,
    category: 'architectures',
  },
  {
    id: 33,
    views: 143,
    comments: 44,
    stars: 31,
    price: 15999,

    isDiscounted: true,
    discountPrice: 12999,

    title: 'Car2',
    imageUrl: card33Img,
    category: 'transport',
  },
  {
    id: 34,
    views: 69,
    comments: 16,
    stars: 12,
    price: 6999,
    title: 'Corvette',
    imageUrl: card34Img,
    category: 'transport',
  },
  {
    id: 35,
    views: 93,
    comments: 24,
    stars: 17,
    price: 9999,

    isDiscounted: true,
    discountPrice: 5999,

    title: 'Old car',
    imageUrl: card35Img,
    category: 'transport',
  },
  {
    id: 36,
    views: 36,
    comments: 6,
    stars: 3,
    price: 2499,
    title: 'Vampire sword',
    imageUrl: card36Img,
    category: 'items',
  },
  {
    id: 37,
    views: 118,
    comments: 31,
    stars: 24,
    price: 13999,
    title: 'Ford',
    imageUrl: card37Img,
    category: 'transport',
  },
  {
    id: 38,
    views: 74,
    comments: 19,
    stars: 13,
    price: 8499,
    title: 'Charger',
    imageUrl: card38Img,
    category: 'transport',
  },
  {
    id: 39,
    views: 55,
    comments: 12,
    stars: 8,
    price: 5499,

    isDiscounted: true,
    discountPrice: 2499,

    title: 'Bolid',
    imageUrl: card39Img,
    category: 'transport',
  },
  {
    id: 40,
    views: 127,
    comments: 38,
    stars: 27,
    price: 14999,
    title: 'Bolid2',
    imageUrl: card40Img,
    category: 'transport',
  },
  {
    id: 41,
    views: 82,
    comments: 20,
    stars: 16,
    price: 7999,

    isDiscounted: true,
    discountPrice: 5999,

    title: 'Map1',
    imageUrl: card41Img,
    category: 'locations',
  },
  {
    id: 42,
    views: 48,
    comments: 9,
    stars: 7,
    price: 4499,
    title: 'Map2',
    imageUrl: card42Img,
    category: 'locations',
  },
  {
    id: 43,
    views: 96,
    comments: 26,
    stars: 18,
    price: 8999,
    title: 'Map3',
    imageUrl: card43Img,
    category: 'locations',
  },
  {
    id: 44,
    views: 110,
    comments: 34,
    stars: 23,
    price: 12999,
    title: 'Map4',
    imageUrl: card44Img,
    category: 'locations',
  },
  {
    id: 45,
    views: 61,
    comments: 14,
    stars: 10,
    price: 6999,
    title: 'Room',
    imageUrl: card45Img,
    category: 'architectures',
  },
  {
    id: 46,
    views: 87,
    comments: 22,
    stars: 15,
    price: 8999,
    title: 'Park',
    imageUrl: card46Img,
    category: 'locations',
  },
  {
    id: 47,
    views: 42,
    comments: 8,
    stars: 5,
    price: 3999,

    isDiscounted: true,
    discountPrice: 1999,

    title: 'Ford2',
    imageUrl: card47Img,
    category: 'transport',
  },
  {
    id: 48,
    views: 79,
    comments: 18,
    stars: 14,
    price: 7999,
    title: 'Axe',
    imageUrl: card48Img,
    category: 'items',
  },
  {
    id: 49,
    views: 135,
    comments: 40,
    stars: 28,
    price: 10999,
    title: 'Helmet',
    imageUrl: card49Img,
    category: 'items',
  },
  {
    id: 50,
    views: 59,
    comments: 13,
    stars: 9,
    price: 5999,
    title: 'Home',
    imageUrl: card50Img,
    category: 'architectures',
  },
  {
    id: 51,
    views: 90,
    comments: 25,
    stars: 17,
    price: 9999,
    title: 'Castle',
    imageUrl: card51Img,
    category: 'architectures',
  },
  {
    id: 52,
    views: 46,
    comments: 10,
    stars: 6,
    price: 3499,
    title: 'City',
    imageUrl: card52Img,
    category: 'locations',
  },
  {
    id: 53,
    views: 104,
    comments: 30,
    stars: 21,
    price: 11999,
    title: 'New city',
    imageUrl: card53Img,
    category: 'locations',
  },
  {
    id: 54,
    views: 94,
    comments: 34,
    stars: 22,
    price: 14999,
    title: 'ChainsawMan x Makima',
    imageUrl: card54Img,
    category: 'characters',
  },
];