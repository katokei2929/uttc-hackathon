import type { User } from '../api'

export function HomePage({ user }: { user: User }) {
  return (
    <main>
      <h1>ようこそ、{user.displayName} さん</h1>
      <p>{user.email} でログインしています。</p>
    </main>
  )
}
