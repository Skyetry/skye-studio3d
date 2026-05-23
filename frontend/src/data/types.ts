export type ModelCard = {
  id: number;
  title: string;
  category: "characters" | "architectures" | "items" | "locations" | "transport";
  price: number;
  imageUrl: string;
  isDiscounted: boolean;
  discountPrice: number;
};