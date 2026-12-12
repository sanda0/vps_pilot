import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useState } from "react"
import api from "@/lib/api"
import { useNavigate } from "react-router"
import { useSetAtom } from "jotai"
import { userAtom } from "@/atoms/user"


export function LoginForm({
  className,
  ...props
}: React.ComponentPropsWithoutRef<"div">) {

  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState("")
  const navigate = useNavigate()

  const setUserAtom = useSetAtom(userAtom)

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setIsLoading(true)
    setError("")

    api.post("/auth/login", { email, password }).then((res) => {
      if (res.status === 200) {
        setIsLoading(false)
        setError("")
        setUserAtom({
          id: res.data.data.id,
          email: res.data.data.email,
          username: res.data.data.username,
          role: res.data.data.role
        })
      
        navigate("/")
      } else if (res.status === 401) {
        setIsLoading(false)
        setError("Invalid email or password")
      }
    }).catch((err) => {
      console.error(err)
      setIsLoading(false)
      setError("An error occurred")
    })
  }

  return (
    <div className={cn("flex flex-col gap-6", className)} {...props}>
      <Card>
        <CardHeader className="text-center">
          <CardTitle className="text-xl">Welcome back</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit}>
            <div className="grid gap-6">
              <div className="grid gap-6">
                <div className="grid gap-2">
                  <Label htmlFor="email">Email</Label>
                  <Input
                    id="email"
                    type="email"
                    placeholder="m@example.com"
                    required
                    onChange={(e) => setEmail(e.target.value)}
                  />
                </div>
                <div className="grid gap-2">
                  <Label htmlFor="password">Password</Label>
                  <Input id="password" type="password" required onChange={(e) => setPassword(e.target.value)} />
                  <p className="text-sm text-muted-foreground">
                    Forgot your password? Ask an admin to reset it.
                  </p>
                </div>
                <Button type="submit" className="w-full">
                  {isLoading ? "Signing in…" : "Login"}
                </Button>
              </div>
              {error && (
                <div className="text-sm text-center text-red-500">
                  {error}
                </div>
              )}
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  )
}
