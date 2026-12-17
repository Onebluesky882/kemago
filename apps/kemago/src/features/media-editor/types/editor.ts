export type MediaType = "image" | "video";

export type EditorTool =
  | "filter"
  | "crop"
  | "adjust"
  | "text"
  | "sticker"
  | "draw";

export type MediaEditorState ={
  uri: string;
  type: MediaType;
  activeTool: EditorTool | null;

  brightness: number;
  contrast: number;
  saturation: number;

  rotation: number;
  filter: string | null;
}