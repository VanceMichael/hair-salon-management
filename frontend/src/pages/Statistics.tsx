import { useState, useEffect } from 'react'
import {
  Box,
  VStack,
  HStack,
  Card,
  CardBody,
  Heading,
  Text,
  Spinner,
  Center,
  SimpleGrid,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  TableContainer,
  Badge,
  Divider,
  FormControl,
  FormLabel,
  Input,
  Button,
  Select,
} from '@chakra-ui/react'
import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
  BarChart,
  Bar,
  PieChart,
  Pie,
  Cell,
} from 'recharts'
import { statisticsApi } from '../services/api'
import type { OverviewStatistics, StylistStatistics, ServiceStatistics, DailyStatistics } from '../types'
import { format, subDays, startOfMonth, endOfMonth } from 'date-fns'
import { zhCN } from 'date-fns/locale'

const COLORS = ['#10b981', '#3b82f6', '#8b5cf6', '#f59e0b', '#ef4444', '#06b6d4', '#ec4899']

function Statistics() {
  const [overview, setOverview] = useState<OverviewStatistics | null>(null)
  const [stylistStats, setStylistStats] = useState<StylistStatistics[]>([])
  const [serviceStats, setServiceStats] = useState<ServiceStatistics[]>([])
  const [dailyStats, setDailyStats] = useState<DailyStatistics[]>([])
  const [loading, setLoading] = useState(true)
  const [dateRange, setDateRange] = useState({
    startDate: format(startOfMonth(new Date()), 'yyyy-MM-dd'),
    endDate: format(endOfMonth(new Date()), 'yyyy-MM-dd'),
  })
  const [quickRange, setQuickRange] = useState('thisMonth')

  const fetchData = async () => {
    try {
      const [overviewRes, stylistRes, serviceRes, dailyRes] = await Promise.all([
        statisticsApi.getOverview(dateRange.startDate, dateRange.endDate),
        statisticsApi.getAllStylistStats(dateRange.startDate, dateRange.endDate),
        statisticsApi.getServiceStats(dateRange.startDate, dateRange.endDate),
        statisticsApi.getDailyStats(dateRange.startDate, dateRange.endDate),
      ])
      
      setOverview(overviewRes.data)
      setStylistStats(stylistRes.data)
      setServiceStats(serviceRes.data)
      setDailyStats(dailyRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [dateRange])

  const handleQuickRangeChange = (value: string) => {
    setQuickRange(value)
    const today = new Date()
    
    switch (value) {
      case 'today':
        const todayStr = format(today, 'yyyy-MM-dd')
        setDateRange({ startDate: todayStr, endDate: todayStr })
        break
      case 'thisWeek':
        const weekStart = subDays(today, today.getDay() - 1)
        setDateRange({
          startDate: format(weekStart, 'yyyy-MM-dd'),
          endDate: format(today, 'yyyy-MM-dd'),
        })
        break
      case 'thisMonth':
        setDateRange({
          startDate: format(startOfMonth(today), 'yyyy-MM-dd'),
          endDate: format(endOfMonth(today), 'yyyy-MM-dd'),
        })
        break
      case 'lastMonth':
        const lastMonth = new Date(today.getFullYear(), today.getMonth() - 1, 1)
        setDateRange({
          startDate: format(startOfMonth(lastMonth), 'yyyy-MM-dd'),
          endDate: format(endOfMonth(lastMonth), 'yyyy-MM-dd'),
        })
        break
    }
  }

  const dailyChartData = dailyStats.map((d) => ({
    date: format(new Date(d.date), 'MM-dd'),
    服务收入: d.totalRevenue,
    产品销售: d.productSales,
    会员充值: d.membershipRecharge,
  }))

  const stylistChartData = stylistStats.map((s) => ({
    name: s.stylistName,
    服务收入: s.totalRevenue,
    产品销售: s.productSales,
    订单数: s.totalAppointments,
  }))

  const servicePieData = serviceStats.map((s) => ({
    name: s.serviceName,
    value: s.totalRevenue,
  }))

  if (loading) {
    return (
      <Center h="60vh">
        <Spinner size="xl" color="brand.500" />
      </Center>
    )
  }

  return (
    <VStack spacing={6} align="stretch">
      <HStack justify="space-between" flexWrap="wrap">
        <Heading size="md">业绩统计</Heading>
        <HStack spacing={4} flexWrap="wrap">
          <FormControl w="auto">
            <Select value={quickRange} onChange={(e) => handleQuickRangeChange(e.target.value)}>
              <option value="today">今天</option>
              <option value="thisWeek">本周</option>
              <option value="thisMonth">本月</option>
              <option value="lastMonth">上月</option>
            </Select>
          </FormControl>
          <FormControl w="auto">
            <Input
              type="date"
              value={dateRange.startDate}
              onChange={(e) => setDateRange({ ...dateRange, startDate: e.target.value })}
            />
          </FormControl>
          <Text>至</Text>
          <FormControl w="auto">
            <Input
              type="date"
              value={dateRange.endDate}
              onChange={(e) => setDateRange({ ...dateRange, endDate: e.target.value })}
            />
          </FormControl>
          <Button colorScheme="brand" onClick={fetchData}>
            查询
          </Button>
        </HStack>
      </HStack>

      <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={6}>
        <Card>
          <CardBody>
            <VStack align="start" spacing={2}>
              <Text fontSize="sm" color="gray.500">
                总营收
              </Text>
              <Text fontSize="3xl" fontWeight="bold" color="brand.600">
                ¥{overview?.totalRevenue?.toFixed(2) || '0.00'}
              </Text>
              <Text fontSize="xs" color="gray.400">
                服务收入 + 产品销售
              </Text>
            </VStack>
          </CardBody>
        </Card>
        <Card>
          <CardBody>
            <VStack align="start" spacing={2}>
              <Text fontSize="sm" color="gray.500">
                服务收入
              </Text>
              <Text fontSize="3xl" fontWeight="bold" color="blue.600">
                ¥{overview?.serviceRevenue?.toFixed(2) || '0.00'}
              </Text>
              <Text fontSize="xs" color="gray.400">
                共 {overview?.completedAppointments || 0} 笔完成预约
              </Text>
            </VStack>
          </CardBody>
        </Card>
        <Card>
          <CardBody>
            <VStack align="start" spacing={2}>
              <Text fontSize="sm" color="gray.500">
                产品销售
              </Text>
              <Text fontSize="3xl" fontWeight="bold" color="purple.600">
                ¥{overview?.productSales?.toFixed(2) || '0.00'}
              </Text>
              <Text fontSize="xs" color="gray.400">
                产品销售金额
              </Text>
            </VStack>
          </CardBody>
        </Card>
        <Card>
          <CardBody>
            <VStack align="start" spacing={2}>
              <Text fontSize="sm" color="gray.500">
                会员充值
              </Text>
              <Text fontSize="3xl" fontWeight="bold" color="green.600">
                ¥{overview?.membershipRecharge?.toFixed(2) || '0.00'}
              </Text>
              <Text fontSize="xs" color="gray.400">
                新增 {overview?.newCustomers || 0} 位客户
              </Text>
            </VStack>
          </CardBody>
        </Card>
      </SimpleGrid>

      <SimpleGrid columns={{ base: 1, lg: 2 }} spacing={6}>
        <Card>
          <CardBody>
            <VStack align="stretch" spacing={4}>
              <Heading size="sm">每日营收趋势</Heading>
              <Divider />
              <Box h="300px">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={dailyChartData}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="date" />
                    <YAxis />
                    <Tooltip />
                    <Legend />
                    <Line type="monotone" dataKey="服务收入" stroke="#10b981" strokeWidth={2} />
                    <Line type="monotone" dataKey="产品销售" stroke="#3b82f6" strokeWidth={2} />
                    <Line type="monotone" dataKey="会员充值" stroke="#8b5cf6" strokeWidth={2} />
                  </LineChart>
                </ResponsiveContainer>
              </Box>
            </VStack>
          </CardBody>
        </Card>

        <Card>
          <CardBody>
            <VStack align="stretch" spacing={4}>
              <Heading size="sm">服务项目营收占比</Heading>
              <Divider />
              <Box h="300px">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={servicePieData}
                      cx="50%"
                      cy="50%"
                      labelLine={false}
                      label={({ name, percent }) => `${name} ${(percent * 100).toFixed(0)}%`}
                      outerRadius={100}
                      fill="#8884d8"
                      dataKey="value"
                    >
                      {servicePieData.map((entry, index) => (
                        <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                      ))}
                    </Pie>
                    <Tooltip />
                  </PieChart>
                </ResponsiveContainer>
              </Box>
            </VStack>
          </CardBody>
        </Card>
      </SimpleGrid>

      <Card>
        <CardBody>
          <VStack align="stretch" spacing={4}>
            <Heading size="sm">发型师业绩排行</Heading>
            <Divider />
            <TableContainer>
              <Table variant="simple">
                <Thead>
                  <Tr>
                    <Th>排名</Th>
                    <Th>发型师</Th>
                    <Th>总预约</Th>
                    <Th>完成预约</Th>
                    <Th>服务收入</Th>
                    <Th>产品销售</Th>
                    <Th>总业绩</Th>
                    <Th>平均客单价</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {stylistStats
                    .sort((a, b) => b.totalRevenueWithProducts - a.totalRevenueWithProducts)
                    .map((s, index) => (
                      <Tr key={s.stylistId}>
                        <Td>
                          <Badge
                            colorScheme={index === 0 ? 'yellow' : index === 1 ? 'gray' : index === 2 ? 'orange' : 'gray'}
                          >
                            {index + 1}
                          </Badge>
                        </Td>
                        <Td fontWeight="medium">{s.stylistName}</Td>
                        <Td>{s.totalAppointments}</Td>
                        <Td>{s.completedAppointments}</Td>
                        <Td color="brand.600" fontWeight="medium">
                          ¥{s.totalRevenue.toFixed(2)}
                        </Td>
                        <Td color="purple.600" fontWeight="medium">
                          ¥{s.productSales.toFixed(2)}
                        </Td>
                        <Td fontWeight="bold" color="green.600">
                          ¥{s.totalRevenueWithProducts.toFixed(2)}
                        </Td>
                        <Td>¥{s.averageRevenue.toFixed(2)}</Td>
                      </Tr>
                    ))}
                </Tbody>
              </Table>
            </TableContainer>
            {stylistStats.length === 0 && (
              <Center py={8}>
                <Text color="gray.500">暂无数据</Text>
              </Center>
            )}
          </VStack>
        </CardBody>
      </Card>

      <Card>
        <CardBody>
          <VStack align="stretch" spacing={4}>
            <Heading size="sm">服务项目统计</Heading>
            <Divider />
            <Box h="300px">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={serviceStats}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="serviceName" />
                  <YAxis />
                  <Tooltip />
                  <Legend />
                  <Bar dataKey="totalBookings" name="预约次数" fill="#3b82f6" />
                  <Bar dataKey="totalRevenue" name="营收" fill="#10b981" />
                </BarChart>
              </ResponsiveContainer>
            </Box>
            <TableContainer>
              <Table variant="simple" size="sm">
                <Thead>
                  <Tr>
                    <Th>服务名称</Th>
                    <Th>分类</Th>
                    <Th>预约次数</Th>
                    <Th>总营收</Th>
                    <Th>平均客单价</Th>
                  </Tr>
                </Thead>
                <Tbody>
                  {serviceStats.map((s) => (
                    <Tr key={s.serviceId}>
                      <Td fontWeight="medium">{s.serviceName}</Td>
                      <Td>
                        <Badge colorScheme="gray">
                          {s.category === 'wash_cut_blow' ? '洗剪吹' : s.category === 'perm_dye' ? '烫染' : '护理'}
                        </Badge>
                      </Td>
                      <Td>{s.totalBookings}</Td>
                      <Td color="brand.600" fontWeight="medium">
                        ¥{s.totalRevenue.toFixed(2)}
                      </Td>
                      <Td>¥{s.averagePrice.toFixed(2)}</Td>
                    </Tr>
                  ))}
                </Tbody>
              </Table>
            </TableContainer>
          </VStack>
        </CardBody>
      </Card>
    </VStack>
  )
}

export default Statistics
