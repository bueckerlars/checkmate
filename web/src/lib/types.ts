// The JSON the API sends; mirrors internal/adapter/httpapi/json.go.

export type Role = 'admin' | 'inviter' | 'user'
export const noteKinds = ['challenge', 'accepted', 'turn', 'draw', 'end', 'chat', 'friend'] as const
export type NoteKind = (typeof noteKinds)[number]

/** The steps of the introduction for new users, in order. */
export const onboardingSteps = ['features', 'notifications', 'style'] as const
export type OnboardingStep = (typeof onboardingSteps)[number]

export interface User {
  id: number
  username: string
  role: Role
  rating: number
  /** Notifications I do not want. */
  muted: NoteKind[]
  /** Where to subscribe with ntfy, empty while it is off. */
  ntfy: string
  /** Next step of the introduction, empty once it is done. */
  onboarding: OnboardingStep | ''
}
export interface Member {
  id: number
  username: string
  role: Role
  blocked: boolean
  invited_by: string
}
export interface Invite {
  id: number
  creator: string
  expires_at: number
  uses: number
}
export interface Passkey {
  id: number
  name: string
  created_at: number
}
export interface Device {
  id: number
  /** Empty if unknown, like the system. */
  browser: string
  system: string
  last_used: number
  current: boolean
}
export type Registration = 'setup' | 'open' | 'invite'

export type Color = 'white' | 'black'
export interface Settings {
  /** Empty for random. */
  color: Color | ''
  /** Seconds, 0 for no limit. */
  initial: number
  increment: number
  rated: boolean
}
export interface Challenge extends Settings {
  id: number
  from: number
  to: number
  from_name: string
  to_name: string
  expires_at: number
}
export interface Friend {
  id: number
  username: string
  rating: number
  state: 'friend' | 'incoming' | 'outgoing'
}
export interface Lobby {
  games: Game[]
  challenges: Challenge[]
  friends: Friend[]
}

export interface Player {
  /** 0 for Stockfish. */
  id: number
  name: string
  deleted: boolean
  rating: number
  change: number
  /** Left on the clock when the server answered. */
  ms: number
}
export interface Message {
  id: number
  user: number
  /** Moves on the board that the author was looking at. */
  ply: number
  text: string
  created_at: number
}
export interface Game {
  id: number
  white: Player
  black: Player
  /** My side, or empty if I only look at it. */
  me: Color | ''
  engine_elo: number
  initial: number
  increment: number
  rated: boolean
  /** Against Stockfish, with the analysis during the game. */
  trainer: boolean
  /** The first position as FEN, empty for the usual one. */
  start: string
  /** Such as e2e4 or e7e8q. */
  moves: string[]
  /** Who offers a draw. */
  offer: Color | ''
  /** Empty while the game runs, * if it was aborted or imported. */
  result: '' | '1-0' | '0-1' | '1/2-1/2' | '*'
  reason:
    | ''
    | 'checkmate'
    | 'resignation'
    | 'timeout'
    | 'abandoned'
    | 'aborted'
    | 'agreement'
    | 'stalemate'
    | 'repetition'
    | 'fifty_moves'
    | 'insufficient_material'
    | 'imported'
  turn_at: number
  /** When I can claim the win, or 0. */
  claim_at: number
  ended_at: number
  messages: Message[]
}
export interface Profile {
  id: number
  username: string
  rating: number
  won: number
  drawn: number
  lost: number
  /** Unix time and the rating from then on. */
  ratings: [number, number][]
}

export interface Evaluation {
  /** Hundredths of a pawn for White, if there is no mate. */
  cp: number
  /** Moves until mate, negative if Black wins. */
  mate: number
  best: string
}
export type Mark = 'brilliant' | 'great' | 'best' | 'good' | 'inaccuracy' | 'mistake' | 'blunder'
export interface Analysis {
  total: number
  /** From the starting position on. */
  evaluations: Evaluation[]
  /** One per move. */
  marks: Mark[]
  white: number
  black: number
}

/** What the trainer tells about the next move. */
export interface Hint {
  about:
    | 'mate'
    | 'mate_soon'
    | 'escape'
    | 'promote'
    | 'capture'
    | 'sacrifice'
    | 'danger'
    | 'castle'
    | 'check'
    | 'attack'
    | 'trade'
    | 'develop'
    | 'pawn'
    | 'improve'
  /** The square of the piece to move; empty at first. */
  from: string
  move: string
}
