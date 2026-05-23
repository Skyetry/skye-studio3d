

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
