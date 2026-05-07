import { useState, useEffect } from 'react'
import {
  Box,
  SimpleGrid,
  Card,
  CardBody,
  HStack,
  VStack,
  Text,
  Heading,
  Icon,
  Badge,
  Divider,
  Spinner,
  Center,
} from '@chakra-ui/react'
import {
  HiOutlineCalendar,
  HiOutlineUserGroup,
  HiOutlineCreditCard,
  HiOutlineCurrencyDollar,
} from 'react-icons/hi'
import { statisticsApi, appointmentApi } from '../services/api'
import type { OverviewStatistics, Appointment } from '../types'
import { format } from 'date-fns'
import { zhCN } from 'date-fns/locale'

const statusColors: Record<string, string> = {
  pending: 'yellow',
  confirmed: 'blue',
  completed: 'green',
  cancelled: 'red',
  no_show: 'gray',
}

const statusLabels: Record<string, string> = {
  pending: '待确认',
  confirmed: '已确认',
  completed: '已完成',
  cancelled: '已取消',
  no_show: '未到店',
}

const StatCard = ({
  title,
  value,
  icon,
  colorScheme,
  subtitle,
}: {
  title: string
  value: string | number
  icon: any
  colorScheme: string
  subtitle?: string
}) => (
  <Card>
    <CardBody>
      <HStack justify="space-between" align="start">
        <VStack align="start" spacing={2}>
          <Text fontSize="sm" color="gray.500" fontWeight="medium">
            {title}
          </Text>
          <Heading size="lg">{value}</Heading>
          {subtitle && (
            <Text fontSize="sm" color="gray.500">
              {subtitle}
            </Text>
          )}
        </VStack>
        <Box
          p={3}
          borderRadius="lg"
          bg={`${colorScheme}.50`}
          color={`${colorScheme}.500`}
        >
          <Icon as={icon} boxSize={8} />
        </Box>
      </HStack>
    </CardBody>
  </Card>
)

function Dashboard() {
  const [overview, setOverview] = useState<OverviewStatistics | null>(null)
  const [todayAppointments, setTodayAppointments] = useState<Appointment[]>([])
  const [loading, setLoading] = useState(true)

  const fetchData = async () => {
    try {
      const today = format(new Date(), 'yyyy-MM-dd')
      
      const [overviewRes, appointmentsRes] = await Promise.all([
        statisticsApi.getOverview(),
        appointmentApi.getAllByDate(today),
      ])
      
      setOverview(overviewRes.data)
      setTodayAppointments(appointmentsRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  if (loading) {
    return (
      <Center h="60vh">
        <Spinner size="xl" color="brand.500" />
      </Center>
    )
  }

  return (
    <VStack spacing={6} align="stretch">
      <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6}>
        <StatCard
          title="今日预约"
          value={todayAppointments.length}
          icon={HiOutlineCalendar}
          colorScheme="brand"
        />
        <StatCard
          title="活跃发型师"
          value={overview?.activeStylists || 0}
          icon={HiOutlineUserGroup}
          colorScheme="blue"
        />
        <StatCard
          title="活跃会员"
          value={overview?.activeMembers || 0}
          icon={HiOutlineCreditCard}
          colorScheme="purple"
        />
        <StatCard
          title="总营收"
          value={`¥${overview?.totalRevenue?.toFixed(2) || '0.00'}`}
          icon={HiOutlineCurrencyDollar}
          colorScheme="green"
          subtitle="包含服务和产品"
        />
      </SimpleGrid>

      <SimpleGrid columns={{ base: 1, md: 2 }} spacing={6}>
        <Card>
          <CardBody>
            <VStack align="stretch" spacing={4}>
              <HStack justify="space-between">
                <Heading size="md">今日预约列表</Heading>
                <Text fontSize="sm" color="gray.500">
                  {format(new Date(), 'yyyy年MM月dd日 EEEE', { locale: zhCN })}
                </Text>
              </HStack>
              <Divider />
              
              {todayAppointments.length === 0 ? (
                <Center py={8}>
                  <Text color="gray.500">今日暂无预约</Text>
                </Center>
              ) : (
                <VStack align="stretch" spacing={3}>
                  {todayAppointments.map((apt) => (
                    <HStack
                      key={apt.id}
                      p={3}
                      bg="gray.50"
                      borderRadius="md"
                      justify="space-between"
                    >
                      <VStack align="start" spacing={1}>
                        <Text fontWeight="medium">
                          {apt.startTime} - {apt.endTime}
                        </Text>
                        <Text fontSize="sm" color="gray.600">
                          {apt.customer?.name || '客户'}
                        </Text>
                        <Text fontSize="sm" color="gray.500">
                          {apt.service?.name}
                        </Text>
                      </VStack>
                      <VStack align="end" spacing={1}>
                        <Badge colorScheme={statusColors[apt.status]}>
                          {statusLabels[apt.status]}
                        </Badge>
                        <Text fontSize="sm" fontWeight="medium" color="brand.600">
                          ¥{apt.totalPrice.toFixed(2)}
                        </Text>
                      </VStack>
                    </HStack>
                  ))}
                </VStack>
              )}
            </VStack>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <VStack align="stretch" spacing={4}>
              <Heading size="md">业绩概览</Heading>
              <Divider />
              
              {overview && (
                <VStack align="stretch" spacing={4}>
                  <HStack justify="space-between">
                    <Text color="gray.600">服务收入</Text>
                    <Text fontWeight="semibold" color="brand.600">
                      ¥{overview.serviceRevenue.toFixed(2)}
                    </Text>
                  </HStack>
                  <Divider />
                  <HStack justify="space-between">
                    <Text color="gray.600">产品销售</Text>
                    <Text fontWeight="semibold" color="blue.600">
                      ¥{overview.productSales.toFixed(2)}
                    </Text>
                  </HStack>
                  <Divider />
                  <HStack justify="space-between">
                    <Text color="gray.600">会员卡充值</Text>
                    <Text fontWeight="semibold" color="purple.600">
                      ¥{overview.membershipRecharge.toFixed(2)}
                    </Text>
                  </HStack>
                  <Divider />
                  <HStack justify="space-between">
                    <Text fontWeight="semibold">新增客户</Text>
                    <Text fontWeight="semibold" color="green.600">
                      {overview.newCustomers} 人
                    </Text>
                  </HStack>
                </VStack>
              )}
            </VStack>
          </CardBody>
        </Card>
      </SimpleGrid>
    </VStack>
  )
}

export default Dashboard
