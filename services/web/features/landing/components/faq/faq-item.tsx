import {
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion";

import type { FaqItemProps } from "./interfaces";

export function FaqItem({ item }: FaqItemProps) {
  return (
    <AccordionItem value={item.question}>
      <div className="px-5">
        <AccordionTrigger>{item.question}</AccordionTrigger>
        <AccordionContent>
          <p className="break-words pt-1 font-editorial leading-relaxed text-foreground">
            {item.answer}
          </p>
        </AccordionContent>
      </div>
    </AccordionItem>
  );
}
