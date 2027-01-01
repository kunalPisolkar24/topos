import type { Review } from "../../interfaces";

export interface ReviewCardProps {
  review: Review;
}

export interface TestimonialsMarqueeProps {
  reviews: Review[];
  reverse?: boolean;
}
