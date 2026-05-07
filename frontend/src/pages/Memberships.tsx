import { useState, useEffect } from 'react'
import {
  Box,
  VStack,
  HStack,
  Card,
  CardBody,
  Heading,
  Text,
  Button,
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  useDisclosure,
  FormControl,
  FormLabel,
  Select,
  Input,
  Textarea,
  Badge,
  Divider,
  Spinner,
  Center,
  useToast,
  SimpleGrid,
  Tag,
  TagLabel,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  TableContainer,
  Accordion,
  AccordionItem,
  AccordionButton,
  AccordionPanel,
  AccordionIcon,
} from '@chakra-ui/react'
import { HiOutlinePlus, HiOutlineCreditCard, HiOutlineArrowUp, HiOutlineArrowDown } from 'react-icons/hi'
import { membershipApi, customerApi } from '../services/api'
import type { MembershipCard, Customer, MembershipTransaction } from '../types'
import { format } from 'date-fns'

const statusColors: Record<string, string> = {
  active: 'green',
  inactive: 'gray',
  suspended: 'red',
}

const statusLabels: Record<string, string> = {
  active: '正常',
  inactive: '停用',
  suspended: '冻结',
}

const transactionTypeLabels: Record<string, string> = {
  recharge: '充值',
  consume: '消费',
  refund: '退款',
}

const transactionTypeColors: Record<string, string> = {
  recharge: 'green',
  consume: 'red',
  refund: 'orange',
}

function Memberships() {
  const [memberships, setMemberships] = useState<MembershipCard[]>([])
  const [customers, setCustomers] = useState<Customer[]>([])
  const [loading, setLoading] = useState(true)
  const [selectedCard, setSelectedCard] = useState<MembershipCard | null>(null)
  const [transactions, setTransactions] = useState<MembershipTransaction[]>([])
  const [formData, setFormData] = useState({
    customerId: '',
    cardType: '普通会员',
    discountRate: 1.0,
    initialRecharge: 0,
  })
  const [rechargeForm, setRechargeForm] = useState({
    amount: 0,
    description: '',
  })
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const { isOpen: isRechargeOpen, onOpen: onRechargeOpen, onClose: onRechargeClose } = useDisclosure()
  const { isOpen: isDetailOpen, onOpen: onDetailOpen, onClose: onDetailClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      const [membershipsRes, customersRes] = await Promise.all([
        membershipApi.getAll(),
        customerApi.getAll(),
      ])
      
      setMemberships(membershipsRes.data)
      setCustomers(customersRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  const handleCreate = async () => {
    try {
      const res = await membershipApi.create({
        customerId: formData.customerId,
        cardType: formData.cardType,
        discountRate: formData.discountRate,
        balance: 0,
        status: 'active',
      })

      if (formData.initialRecharge > 0) {
        await membershipApi.recharge(res.data.id, formData.initialRecharge, '开卡充值')
      }

      toast({
        title: '开卡成功',
        status: 'success',
        duration: 3000,
      })

      onClose()
      fetchData()
      setFormData({
        customerId: '',
        cardType: '普通会员',
        discountRate: 1.0,
        initialRecharge: 0,
      })
    } catch (error: any) {
      toast({
        title: '创建失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleRecharge = async () => {
    if (!selectedCard) return

    try {
      await membershipApi.recharge(selectedCard.id, rechargeForm.amount, rechargeForm.description)
      
      toast({
        title: '充值成功',
        status: 'success',
        duration: 3000,
      })

      onRechargeClose()
      fetchData()
      setRechargeForm({ amount: 0, description: '' })
    } catch (error: any) {
      toast({
        title: '充值失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const handleUpdateStatus = async (card: MembershipCard, status: string) => {
    try {
      await membershipApi.updateStatus(card.id, status)
      toast({
        title: '状态更新成功',
        status: 'success',
        duration: 3000,
      })
      fetchData()
    } catch (error: any) {
      toast({
        title: '更新失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const openDetail = async (card: MembershipCard) => {
    setSelectedCard(card)
    try {
      const res = await membershipApi.getTransactions(card.id, 20)
      setTransactions(res.data)
    } catch {
      setTransactions([])
    }
    onDetailOpen()
  }

  const openRecharge = (card: MembershipCard) => {
    setSelectedCard(card)
    onRechargeOpen()
  }

  if (loading) {
    return (
      <Center h="60vh">
        <Spinner size="xl" color="brand.500" />
      </Center>
    )
  }

  return (
    <VStack spacing={6} align="stretch">
      <HStack justify="space-between">
        <Heading size="md">会员卡管理</Heading>
        <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOpen}>
          新开会员卡
        </Button>
      </HStack>

      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
        {memberships.map((card) => (
          <Card key={card.id}>
            <CardBody>
              <VStack align="stretch" spacing={4}>
                <HStack justify="space-between">
                  <HStack>
                    <HiOutlineCreditCard size={32} style={{ color: '#10b981' }} />
                    <VStack align="start" spacing={0}>
                      <Text fontWeight="semibold">{card.cardType}</Text>
                      <Text fontSize="xs" color="gray.500" fontFamily="monospace">
                        {card.cardNumber}
                      </Text>
                    </VStack>
                  </HStack>
                  <Badge colorScheme={statusColors[card.status]}>
                    {statusLabels[card.status]}
                  </Badge>
                </HStack>

                <Divider />

                <HStack justify="space-between">
                  <VStack align="start" spacing={0}>
                    <Text fontSize="sm" color="gray.500">
                      余额
                    </Text>
                    <Text fontSize="2xl" fontWeight="bold" color="brand.600">
                      ¥{card.balance.toFixed(2)}
                    </Text>
                  </VStack>
                  <VStack align="end" spacing={0}>
                    <Text fontSize="sm" color="gray.500">
                      折扣
                    </Text>
                    <Text fontSize="lg" fontWeight="semibold">
                      {(card.discountRate * 10).toFixed(1)} 折
                    </Text>
                  </VStack>
                </HStack>

                <HStack justify="space-between">
                  <Text fontSize="sm" color="gray.500">
                    累计充值: <Text as="span" color="green.600" fontWeight="medium">¥{card.totalRecharge.toFixed(2)}</Text>
                  </Text>
                  <Text fontSize="sm" color="gray.500">
                    累计消费: <Text as="span" color="red.600" fontWeight="medium">¥{card.totalConsume.toFixed(2)}</Text>
                  </Text>
                </HStack>

                {card.customer && (
                  <>
                    <Divider />
                    <HStack>
                      <Text fontSize="sm" color="gray.500">
                        持卡人:
                      </Text>
                      <Text fontSize="sm" fontWeight="medium">
                        {card.customer.name}
                      </Text>
                      <Text fontSize="sm" color="gray.500">
                        {card.customer.phone}
                      </Text>
                    </HStack>
                  </>
                )}

                <Divider />

                <HStack justify="flex-end" spacing={2}>
                  <Button size="sm" variant="ghost" onClick={() => openDetail(card)}>
                    交易记录
                  </Button>
                  {card.status === 'active' && (
                    <Button size="sm" colorScheme="green" onClick={() => openRecharge(card)}>
                      充值
                    </Button>
                  )}
                  {card.status === 'active' ? (
                    <Button
                      size="sm"
                      variant="ghost"
                      colorScheme="red"
                      onClick={() => handleUpdateStatus(card, 'inactive')}
                    >
                      停用
                    </Button>
                  ) : (
                    <Button
                      size="sm"
                      variant="ghost"
                      colorScheme="green"
                      onClick={() => handleUpdateStatus(card, 'active')}
                    >
                      恢复
                    </Button>
                  )}
                </HStack>
              </VStack>
            </CardBody>
          </Card>
        ))}
      </SimpleGrid>

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新开会员卡</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>选择客户</FormLabel>
                <Select
                  value={formData.customerId}
                  onChange={(e) => setFormData({ ...formData, customerId: e.target.value })}
                  placeholder="请选择客户"
                >
                  {customers.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} - {c.phone}
                    </option>
                  ))}
                </Select>
              </FormControl>
              <FormControl isRequired>
                <FormLabel>会员卡类型</FormLabel>
                <Select
                  value={formData.cardType}
                  onChange={(e) => setFormData({ ...formData, cardType: e.target.value })}
                >
                  <option value="普通会员">普通会员</option>
                  <option value="银卡会员">银卡会员</option>
                  <option value="金卡会员">金卡会员</option>
                  <option value="钻石会员">钻石会员</option>
                </Select>
              </FormControl>
              <FormControl isRequired>
                <FormLabel>折扣率</FormLabel>
                <NumberInput
                  value={formData.discountRate}
                  onChange={(valueString) =>
                    setFormData({ ...formData, discountRate: parseFloat(valueString) || 1.0 })
                  }
                  min={0}
                  max={1}
                  step={0.1}
                  precision={1}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
                <Text fontSize="xs" color="gray.500" mt={1}>
                  1.0 表示不打折，0.9 表示9折
                </Text>
              </FormControl>
              <FormControl>
                <FormLabel>开卡充值金额</FormLabel>
                <NumberInput
                  value={formData.initialRecharge}
                  onChange={(valueString) =>
                    setFormData({ ...formData, initialRecharge: parseFloat(valueString) || 0 })
                  }
                  min={0}
                  precision={2}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreate}>
              开卡
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>

      <Modal isOpen={isRechargeOpen} onClose={onRechargeClose} size="md">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>会员卡充值</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              {selectedCard && (
                <Card bg="gray.50">
                  <CardBody>
                    <HStack justify="space-between">
                      <VStack align="start">
                        <Text fontSize="sm" color="gray.500">
                          卡号
                        </Text>
                        <Text fontFamily="monospace">{selectedCard.cardNumber}</Text>
                      </VStack>
                      <VStack align="end">
                        <Text fontSize="sm" color="gray.500">
                          当前余额
                        </Text>
                        <Text fontSize="lg" fontWeight="bold" color="brand.600">
                          ¥{selectedCard.balance.toFixed(2)}
                        </Text>
                      </VStack>
                    </HStack>
                  </CardBody>
                </Card>
              )}
              <FormControl isRequired>
                <FormLabel>充值金额</FormLabel>
                <NumberInput
                  value={rechargeForm.amount}
                  onChange={(valueString) =>
                    setRechargeForm({ ...rechargeForm, amount: parseFloat(valueString) || 0 })
                  }
                  min={0}
                  precision={2}
                >
                  <NumberInputField />
                  <NumberInputStepper>
                    <NumberIncrementStepper />
                    <NumberDecrementStepper />
                  </NumberInputStepper>
                </NumberInput>
              </FormControl>
              <FormControl>
                <FormLabel>备注</FormLabel>
                <Textarea
                  value={rechargeForm.description}
                  onChange={(e) => setRechargeForm({ ...rechargeForm, description: e.target.value })}
                  placeholder="请输入备注（可选）"
                  rows={2}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onRechargeClose}>
              取消
            </Button>
            <Button colorScheme="green" onClick={handleRecharge}>
              确认充值
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>

      <Modal isOpen={isDetailOpen} onClose={onDetailClose} size="xl">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>交易记录 - {selectedCard?.cardNumber}</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            {selectedCard && (
              <VStack spacing={4} align="stretch">
                <HStack justify="space-between">
                  <Text>持卡人: {selectedCard.customer?.name || '-'}</Text>
                  <Text>
                    当前余额: <Text as="span" fontWeight="bold" color="brand.600">¥{selectedCard.balance.toFixed(2)}</Text>
                  </Text>
                </HStack>
                <Divider />
                <TableContainer>
                  <Table variant="simple" size="sm">
                    <Thead>
                      <Tr>
                        <Th>时间</Th>
                        <Th>类型</Th>
                        <Th>金额</Th>
                        <Th>变动前</Th>
                        <Th>变动后</Th>
                        <Th>备注</Th>
                      </Tr>
                    </Thead>
                    <Tbody>
                      {transactions.map((t) => (
                        <Tr key={t.id}>
                          <Td>{format(new Date(t.createdAt), 'yyyy-MM-dd HH:mm')}</Td>
                          <Td>
                            <Badge colorScheme={transactionTypeColors[t.transactionType]}>
                              {transactionTypeLabels[t.transactionType]}
                            </Badge>
                          </Td>
                          <Td
                            color={
                              t.transactionType === 'recharge'
                                ? 'green.600'
                                : t.transactionType === 'refund'
                                ? 'orange.600'
                                : 'red.600'
                            }
                            fontWeight="medium"
                          >
                            {t.transactionType === 'recharge' ? '+' : '-'}{t.amount.toFixed(2)}
                          </Td>
                          <Td>{t.balanceBefore.toFixed(2)}</Td>
                          <Td>{t.balanceAfter.toFixed(2)}</Td>
                          <Td fontSize="sm" color="gray.500">
                            {t.description || '-'}
                          </Td>
                        </Tr>
                      ))}
                    </Tbody>
                  </Table>
                </TableContainer>
                {transactions.length === 0 && (
                  <Center py={8}>
                    <Text color="gray.500">暂无交易记录</Text>
                  </Center>
                )}
              </VStack>
            )}
          </ModalBody>
          <ModalFooter>
            <Button onClick={onDetailClose}>关闭</Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Memberships
