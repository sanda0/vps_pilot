import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@/components/ui/tabs"
import MetricsTab from "./metrics-tab"
import AlertTab from "./alert-tab"
import ServicesTab from "./services-tab"




export function NodeViewTabs() {
  return (
    <Tabs defaultValue="metrics" className="w-full">
      <TabsList className="grid grid-cols-3 w-fit">
        <TabsTrigger value="metrics">Metrics</TabsTrigger>
        <TabsTrigger value="services">Services</TabsTrigger>
        <TabsTrigger value="alerts">Alerts</TabsTrigger>
      </TabsList>
      <TabsContent value="metrics" className="p-2">
        <MetricsTab></MetricsTab>
      </TabsContent>
      <TabsContent value="services" className="p-2">
        <ServicesTab></ServicesTab>
      </TabsContent>
      <TabsContent value="alerts" className="p-2">
        <AlertTab></AlertTab>
      </TabsContent>
      
    </Tabs >
  )
}
