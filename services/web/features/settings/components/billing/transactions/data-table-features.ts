import {
  columnVisibilityFeature,
  rowPaginationFeature,
  tableFeatures,
} from "@tanstack/react-table"

export const dataTableFeatures = tableFeatures({
  columnVisibilityFeature,
  rowPaginationFeature,
})

export type DataTableFeatures = typeof dataTableFeatures
