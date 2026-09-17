import type { CellDTO, StarDTO } from "@/lib/types";

export interface SelectedStarContext {
  star: StarDTO;
  cell: CellDTO;
}
