import { useState, useEffect } from 'react'
import {
  Box,
  Flex,
  HStack,
  VStack,
  Text,
  Icon,
  Drawer,
  DrawerOverlay,
  DrawerContent,
  DrawerHeader,
  DrawerBody,
  useDisclosure,
  useBreakpointValue,
  Divider,
} from '@chakra-ui/react'
import { Routes, Route, useNavigate, useLocation } from 'react-router-dom'
import {
  HiOutlineCalendar,
  HiOutlineUserGroup,
  HiOutlineScissors,
  HiOutlineCreditCard,
  HiOutlineShoppingBag,
  HiOutlineChartBar,
  HiOutlineHome,
  HiMenu,
  HiOutlineUsers,
} from 'react-icons/hi'
import Dashboard from './pages/Dashboard'
import Appointments from './pages/Appointments'
import Stylists from './pages/Stylists'
import Services from './pages/Services'
import Memberships from './pages/Memberships'
import Products from './pages/Products'
import Statistics from './pages/Statistics'
import Customers from './pages/Customers'

const navItems = [
  { path: '/', label: '仪表盘', icon: HiOutlineHome },
  { path: '/appointments', label: '预约管理', icon: HiOutlineCalendar },
  { path: '/stylists', label: '发型师管理', icon: HiOutlineUserGroup },
  { path: '/services', label: '服务项目', icon: HiOutlineScissors },
  { path: '/customers', label: '客户管理', icon: HiOutlineUsers },
  { path: '/memberships', label: '会员卡', icon: HiOutlineCreditCard },
  { path: '/products', label: '产品销售', icon: HiOutlineShoppingBag },
  { path: '/statistics', label: '业绩统计', icon: HiOutlineChartBar },
]

const NavItem = ({ item, isActive, onClick }: { item: any; isActive: boolean; onClick?: () => void }) => {
  const navigate = useNavigate()
  
  return (
    <HStack
      py={3}
      px={4}
      cursor="pointer"
      borderRadius="md"
      bg={isActive ? 'brand.50' : 'transparent'}
      color={isActive ? 'brand.600' : 'gray.600'}
      _hover={{ bg: isActive ? 'brand.50' : 'gray.50' }}
      transition="all 0.2s"
      onClick={() => {
        navigate(item.path)
        onClick?.()
      }}
    >
      <Icon as={item.icon} boxSize={5} />
      <Text fontWeight={isActive ? 'semibold' : 'medium'}>{item.label}</Text>
    </HStack>
  )
}

const Sidebar = ({ onClose }: { onClose?: () => void }) => {
  const location = useLocation()
  
  return (
    <Box py={4}>
      <VStack align="stretch" spacing={1}>
        {navItems.map((item) => (
          <NavItem
            key={item.path}
            item={item}
            isActive={location.pathname === item.path}
            onClick={onClose}
          />
        ))}
      </VStack>
    </Box>
  )
}

function App() {
  const { isOpen, onOpen, onClose } = useDisclosure()
  const isMobile = useBreakpointValue({ base: true, md: false })
  const location = useLocation()
  const [currentPath, setCurrentPath] = useState(location.pathname)

  useEffect(() => {
    setCurrentPath(location.pathname)
  }, [location])

  const getPageTitle = () => {
    const item = navItems.find((item) => item.path === currentPath)
    return item?.label || '美发沙龙管理系统'
  }

  return (
    <Box minH="100vh" bg="gray.50">
      <Flex minH="100vh">
        {!isMobile && (
          <Box w="260px" bg="white" borderRight="1px" borderColor="gray.200" pos="fixed" h="100vh">
            <VStack align="stretch" h="100%">
              <Box py={6} px={4} borderBottom="1px" borderColor="gray.200">
                <HStack spacing={3}>
                  <Icon as={HiOutlineScissors} boxSize={8} color="brand.500" />
                  <Text fontSize="xl" fontWeight="bold" color="gray.800">
                    美发沙龙
                  </Text>
                </HStack>
              </Box>
              <Box flex={1} px={4}>
                <Sidebar />
              </Box>
              <Box py={4} px={4} borderTop="1px" borderColor="gray.200">
                <Text fontSize="sm" color="gray.500">
                  版本 1.0.0
                </Text>
              </Box>
            </VStack>
          </Box>
        )}

        {isMobile && (
          <Drawer isOpen={isOpen} placement="left" onClose={onClose}>
            <DrawerOverlay />
            <DrawerContent>
              <DrawerHeader borderBottom="1px" borderColor="gray.200">
                <HStack spacing={3}>
                  <Icon as={HiOutlineScissors} boxSize={8} color="brand.500" />
                  <Text fontSize="xl" fontWeight="bold" color="gray.800">
                    美发沙龙
                  </Text>
                </HStack>
              </DrawerHeader>
              <DrawerBody>
                <Sidebar onClose={onClose} />
              </DrawerBody>
            </DrawerContent>
          </Drawer>
        )}

        <Box flex={1} ml={isMobile ? 0 : '260px'}>
          <Box
            bg="white"
            borderBottom="1px"
            borderColor="gray.200"
            px={6}
            py={4}
            pos="sticky"
            top={0}
            zIndex={10}
          >
            <HStack justify="space-between">
              <HStack>
                {isMobile && (
                  <Icon as={HiMenu} boxSize={6} cursor="pointer" onClick={onOpen} mr={4} />
                )}
                <Text fontSize="xl" fontWeight="semibold" color="gray.800">
                  {getPageTitle()}
                </Text>
              </HStack>
            </HStack>
          </Box>

          <Box p={6}>
            <Routes>
              <Route path="/" element={<Dashboard />} />
              <Route path="/appointments" element={<Appointments />} />
              <Route path="/stylists" element={<Stylists />} />
              <Route path="/services" element={<Services />} />
              <Route path="/customers" element={<Customers />} />
              <Route path="/memberships" element={<Memberships />} />
              <Route path="/products" element={<Products />} />
              <Route path="/statistics" element={<Statistics />} />
            </Routes>
          </Box>
        </Box>
      </Flex>
    </Box>
  )
}

export default App
