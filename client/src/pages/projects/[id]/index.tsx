import { useState, useEffect } from "react";
import { useCan } from "@/hooks/use-role";
import { useParams, Link, useNavigate } from "react-router";
import { projectsApi } from "@/lib/api";
import { Project } from "@/types/project";
import { ProjectCommands } from "@/components/project-commands";
import { ProjectInfo } from "@/components/project-info";
import { ProjectLogs } from "@/components/project-logs";
import { ProjectBackups } from "@/components/project-backups";
import { ProjectCron } from "@/components/project-cron";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  ArrowLeft,
  Trash2,
  Terminal,
  ScrollText,
  Archive,
  Clock,
  Loader2,
} from "lucide-react";
import { useToast } from "@/hooks/use-toast";
import { ProjectDeleteDialog } from "@/components/project-delete-dialog";
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";

export default function ProjectDetailsPage() {
  const isAdmin = useCan("admin");
  const { id } = useParams<{ id: string }>();
  const [project, setProject] = useState<Project | null>(null);
  const [loading, setLoading] = useState(true);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const { toast } = useToast();
  const navigate = useNavigate();

  useEffect(() => {
    if (id) fetchProject();
  }, [id]);

  const fetchProject = async () => {
    if (!id) return;
    try {
      setLoading(true);
      const data = await projectsApi.get(id);
      setProject(data);
    } catch {
      toast({
        variant: "destructive",
        title: "Error",
        description: "Failed to load project details",
      });
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async () => {
    if (!id) return;
    setDeleting(true);
    try {
      await projectsApi.delete(id);
      toast({ title: "Success", description: "Project removed successfully" });
      navigate("/projects");
    } catch {
      toast({
        variant: "destructive",
        title: "Error",
        description: "Failed to remove project",
      });
    } finally {
      setDeleting(false);
    }
  };

  if (loading) {
    return (
      <div className="flex-1 flex items-center justify-center py-12">
        <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
      </div>
    );
  }

  if (!project) {
    return (
      <div className="flex-1 space-y-6 p-8">
        <div className="text-center py-12">
          <p className="text-muted-foreground">Project not found</p>
          <Button asChild className="mt-4">
            <Link to="/projects">
              <ArrowLeft className="mr-2 h-4 w-4" />
              Back to Projects
            </Link>
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 space-y-6 p-8">
      {/* Breadcrumb */}
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink href="/">Home</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbLink href="/projects">Projects</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>{project.name}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      {/* Header */}
      <div className="flex items-start justify-between">
        <div className="flex items-center gap-3">
          <Button variant="ghost" size="icon" asChild>
            <Link to="/projects">
              <ArrowLeft className="h-4 w-4" />
            </Link>
          </Button>
          <div>
            <h1 className="text-3xl font-bold tracking-tight">
              {project.name}
            </h1>
            {project.tech && project.tech.length > 0 && (
              <div className="flex flex-wrap gap-1 mt-2">
                {project.tech.map((t) => (
                  <Badge key={t} variant="secondary">
                    {t}
                  </Badge>
                ))}
              </div>
            )}
          </div>
        </div>
        {isAdmin && (
          <Button variant="destructive" onClick={() => setDeleteDialogOpen(true)}>
            <Trash2 className="mr-2 h-4 w-4" />
            Remove
          </Button>
        )}
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Project Info */}
        <div className="md:col-span-2">
          <ProjectInfo project={project} />
        </div>

        {/* Commands and their runs */}
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Terminal className="h-5 w-5" />
              Commands
            </CardTitle>
            <CardDescription>
              Commands defined in config.vpspilot.json, and the runs started from the dashboard
            </CardDescription>
          </CardHeader>
          <CardContent>
            <ProjectCommands project={project} />
          </CardContent>
        </Card>

        {/* Cron jobs */}
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Clock className="h-5 w-5" />
              Cron jobs
            </CardTitle>
            <CardDescription>
              Commands the node's agent runs on the schedules in config.vpspilot.json, as the
              owner of the config file. Run one now from Commands.
            </CardDescription>
          </CardHeader>
          <CardContent>
            {project.cron && project.cron.length > 0 ? (
              <ProjectCron project={project} />
            ) : (
              <p className="text-sm text-muted-foreground py-4 text-center">
                No cron jobs defined
              </p>
            )}
          </CardContent>
        </Card>

        {/* Logs */}
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <ScrollText className="h-5 w-5" />
              Logs
            </CardTitle>
            <CardDescription>
              {project.logs && project.logs.length > 0 ? (
                <>
                  Files in{" "}
                  {project.logs.map((logPath, i) => (
                    <span key={logPath}>
                      {i > 0 && ", "}
                      <code className="font-mono">{logPath}</code>
                    </span>
                  ))}
                  , read as the owner of config.vpspilot.json
                </>
              ) : (
                "Log folders configured for this project"
              )}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {project.logs && project.logs.length > 0 ? (
              <ProjectLogs projectId={project.id} />
            ) : (
              <p className="text-sm text-muted-foreground py-4 text-center">
                No log paths configured
              </p>
            )}
          </CardContent>
        </Card>

        {/* Backups */}
        <Card className="md:col-span-2">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Archive className="h-5 w-5" />
              Backups
            </CardTitle>
            <CardDescription>
              Zips of what config.vpspilot.json declares, made by the node's agent
            </CardDescription>
          </CardHeader>
          <CardContent>
            {project.backups ? (
              <ProjectBackups project={project} backups={project.backups} />
            ) : (
              <p className="text-sm text-muted-foreground py-4 text-center">
                No backup config defined
              </p>
            )}
          </CardContent>
        </Card>
      </div>

      <ProjectDeleteDialog
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        onConfirm={handleDelete}
        projectName={project.name}
        isLoading={deleting}
      />
    </div>
  );
}
