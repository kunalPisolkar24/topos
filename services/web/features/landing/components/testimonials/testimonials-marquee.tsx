import { Marquee } from "@/components/ui/marquee";

import type { TestimonialsMarqueeProps } from "./interfaces";
import { ReviewCard } from "./review-card";

export function TestimonialsMarquee({ reviews, reverse = false }: TestimonialsMarqueeProps) {
  return (
    <Marquee duration="20s" pauseOnHover reverse={reverse} fadeEdges>
      {reviews.map((review) => (
        <ReviewCard key={review.username} review={review} />
      ))}
    </Marquee>
  );
}
