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
  Avatar,
  Divider,
  Spinner,
  Center,
  useToast,
  SimpleGrid,
  Tag,
  TagLabel,
  Icon,
  Accordion,
  AccordionItem,
  AccordionButton,
  AccordionPanel,
  AccordionIcon,
  Checkbox,
  FormErrorMessage,
} from '@chakra-ui/react'
import { HiOutlinePlus, HiOutlineClock } from 'react-icons/hi'
import { stylistApi, skillApi } from '../services/api'
import type { Stylist, Skill, Schedule } from '../types'

const skillLevelLabels: Record<string, string> = {
  junior: '初级发型师',
  intermediate: '中级发型师',
  senior: '高级发型师',
  master: '技术总监',
}

const skillLevelColors: Record<string, string> = {
  junior: 'gray',
  intermediate: 'blue',
  senior: 'purple',
  master: 'brand',
}

const dayLabels: Record<string, string> = {
  monday: '周一',
  tuesday: '周二',
  wednesday: '周三',
  thursday: '周四',
  friday: '周五',
  saturday: '周六',
  sunday: '周日',
}

function Stylists() {
  const [stylists, setStylists] = useState<Stylist[]>([])
  const [skills, setSkills] = useState<Skill[]>([])
  const [loading, setLoading] = useState(true)
  const [formData, setFormData] = useState({
    name: '',
    phone: '',
    email: '',
    skillLevel: 'junior',
    description: '',
    maxDailyHours: 8,
    maxWeeklyHours: 40,
  })
  const [scheduleForm, setScheduleForm] = useState<Schedule[]>([])
  const [selectedStylist, setSelectedStylist] = useState<Stylist | null>(null)
  
  const { isOpen, onOpen, onClose } = useDisclosure()
  const { isOpen: isScheduleOpen, onOpen: onScheduleOpen, onClose: onScheduleClose } = useDisclosure()
  const toast = useToast()

  const fetchData = async () => {
    try {
      const [stylistsRes, skillsRes] = await Promise.all([
        stylistApi.getAll(),
        skillApi.getAll(),
      ])
      
      setStylists(stylistsRes.data)
      setSkills(skillsRes.data)
    } catch (error) {
      console.error('Failed to fetch data:', error)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchData()
  }, [])

  const handleToggleActive = async (stylist: Stylist) => {
    try {
      await stylistApi.update(stylist.id, { isActive: !stylist.isActive })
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

  const handleSaveSchedule = async () => {
    if (!selectedStylist) return

    try {
      await stylistApi.setSchedule(selectedStylist.id, scheduleForm)
      toast({
        title: '排班保存成功',
        status: 'success',
        duration: 3000,
      })
      onScheduleClose()
      fetchData()
    } catch (error: any) {
      toast({
        title: '保存失败',
        description: error.response?.data?.error || '未知错误',
        status: 'error',
        duration: 3000,
      })
    }
  }

  const openScheduleModal = (stylist: Stylist) => {
    setSelectedStylist(stylist)
    const defaultSchedule: Schedule[] = [
      'monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'
    ].map((day) => {
      const existing = stylist.schedules?.find(s => s.dayOfWeek === day)
      return {
        id: existing?.id,
        stylistId: stylist.id,
        dayOfWeek: day as any,
        startTime: existing?.startTime || '09:00',
        endTime: existing?.endTime || '18:00',
        isWorkingDay: day !== 'sunday' ? true : false,
        createdAt: '',
        updatedAt: '',
      }
    })
    setScheduleForm(defaultSchedule)
    onScheduleOpen()
  }

  const validatePhone = (phone: string): boolean => {
    const phoneRegex = /^[\d\-+ ]{11,15}$/
    return phoneRegex.test(phone)
  }

  const handleCreate = async () => {
    if (!formData.name.trim()) {
      toast({
        title: '请输入姓名',
        status: 'error',
        duration: 3000,
      })
      return
    }
    if (!formData.phone.trim()) {
      toast({
        title: '请输入手机号',
        status: 'error',
        duration: 3000,
      })
      return
    }
    if (!validatePhone(formData.phone)) {
      toast({
        title: '手机号格式不正确',
        description: '请输入11-15位数字，可包含-、+、空格',
        status: 'error',
        duration: 3000,
      })
      return
    }

    try {
      await stylistApi.create({
        ...formData as any,
        isActive: true,
      })

      toast({
        title: '创建成功',
        status: 'success',
        duration: 3000,
      })

      onClose()
      fetchData()
      setFormData({
        name: '',
        phone: '',
        email: '',
        skillLevel: 'junior',
        description: '',
        maxDailyHours: 8,
        maxWeeklyHours: 40,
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
        <Heading size="md">发型师管理</Heading>
        <Button leftIcon={<HiOutlinePlus />} colorScheme="brand" onClick={onOpen}>
          新增发型师
        </Button>
      </HStack>

      <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
        {stylists.map((stylist) => (
          <Card key={stylist.id}>
            <CardBody>
              <VStack align="stretch" spacing={4}>
                <HStack justify="space-between">
                  <HStack>
                    <Avatar name={stylist.name} src={stylist.avatarUrl} size="lg" />
                    <VStack align="start" spacing={1}>
                      <Text fontWeight="semibold" fontSize="lg">
                        {stylist.name}
                      </Text>
                      <Badge colorScheme={skillLevelColors[stylist.skillLevel]}>
                        {skillLevelLabels[stylist.skillLevel]}
                      </Badge>
                    </VStack>
                  </HStack>
                  <Badge colorScheme={stylist.isActive ? 'green' : 'gray'}>
                    {stylist.isActive ? '在职' : '离职'}
                  </Badge>
                </HStack>

                <Divider />

                <VStack align="start" spacing={2}>
                  <HStack>
                    <Text fontSize="sm" color="gray.500" w="60px">电话:</Text>
                    <Text fontSize="sm">{stylist.phone}</Text>
                  </HStack>
                  {stylist.email && (
                    <HStack>
                      <Text fontSize="sm" color="gray.500" w="60px">邮箱:</Text>
                      <Text fontSize="sm">{stylist.email}</Text>
                    </HStack>
                  )}
                  <HStack>
                    <Icon as={HiOutlineClock} boxSize={4} color="gray.500" />
                    <Text fontSize="sm" color="gray.500">
                      每日最多 {stylist.maxDailyHours} 小时 / 每周最多 {stylist.maxWeeklyHours} 小时
                    </Text>
                  </HStack>
                </VStack>

                {stylist.skills && stylist.skills.length > 0 && (
                  <>
                    <Divider />
                    <VStack align="start" spacing={2}>
                      <Text fontSize="sm" fontWeight="medium">技能标签</Text>
                      <HStack flexWrap="wrap" spacing={2}>
                        {stylist.skills.map((skill) => (
                          <Tag key={skill.id} size="sm" colorScheme="brand">
                            <TagLabel>{skill.name}</TagLabel>
                          </Tag>
                        ))}
                      </HStack>
                    </VStack>
                  </>
                )}

                {stylist.schedules && stylist.schedules.length > 0 && (
                  <>
                    <Divider />
                    <Accordion allowToggle>
                      <AccordionItem border="none">
                        <h2>
                          <AccordionButton px={0}>
                            <Box flex="1" textAlign="left">
                              <Text fontSize="sm" fontWeight="medium">工作排班</Text>
                            </Box>
                            <AccordionIcon />
                          </AccordionButton>
                        </h2>
                        <AccordionPanel px={0}>
                          <VStack align="stretch" spacing={1}>
                            {stylist.schedules
                              .sort((a, b) => {
                                const order = ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday']
                                return order.indexOf(a.dayOfWeek) - order.indexOf(b.dayOfWeek)
                              })
                              .map((schedule) => (
                                <HStack
                                  key={schedule.dayOfWeek}
                                  justify="space-between"
                                  py={1}
                                >
                                  <Text fontSize="sm" w="40px" color="gray.600">
                                    {dayLabels[schedule.dayOfWeek]}
                                  </Text>
                                  <Text
                                    fontSize="sm"
                                    color={schedule.isWorkingDay ? 'gray.800' : 'gray.400'}
                                  >
                                    {schedule.isWorkingDay
                                      ? `${schedule.startTime} - ${schedule.endTime}`
                                      : '休息'}
                                  </Text>
                                </HStack>
                              ))}
                          </VStack>
                        </AccordionPanel>
                      </AccordionItem>
                    </Accordion>
                  </>
                )}

                <Divider />

                <HStack justify="flex-end" spacing={2}>
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => openScheduleModal(stylist)}
                  >
                    排班
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    colorScheme={stylist.isActive ? 'red' : 'green'}
                    onClick={() => handleToggleActive(stylist)}
                  >
                    {stylist.isActive ? '离职' : '恢复'}
                  </Button>
                </HStack>
              </VStack>
            </CardBody>
          </Card>
        ))}
      </SimpleGrid>

      <Modal isOpen={isOpen} onClose={onClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>新增发型师</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              <FormControl isRequired>
                <FormLabel>姓名</FormLabel>
                <Input
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder="请输入姓名"
                />
              </FormControl>
              <FormControl isRequired>
                <FormLabel>手机号</FormLabel>
                <Input
                  value={formData.phone}
                  onChange={(e) => setFormData({ ...formData, phone: e.target.value })}
                  placeholder="请输入手机号"
                />
              </FormControl>
              <FormControl>
                <FormLabel>邮箱</FormLabel>
                <Input
                  value={formData.email}
                  onChange={(e) => setFormData({ ...formData, email: e.target.value })}
                  placeholder="请输入邮箱"
                />
              </FormControl>
              <FormControl isRequired>
                <FormLabel>技能等级</FormLabel>
                <Select
                  value={formData.skillLevel}
                  onChange={(e) => setFormData({ ...formData, skillLevel: e.target.value })}
                >
                  <option value="junior">初级发型师</option>
                  <option value="intermediate">中级发型师</option>
                  <option value="senior">高级发型师</option>
                  <option value="master">技术总监</option>
                </Select>
              </FormControl>
              <HStack w="100%" spacing={4}>
                <FormControl flex={1}>
                  <FormLabel>每日最多工时</FormLabel>
                  <Input
                    type="number"
                    value={formData.maxDailyHours}
                    onChange={(e) => setFormData({ ...formData, maxDailyHours: parseInt(e.target.value) || 8 })}
                  />
                </FormControl>
                <FormControl flex={1}>
                  <FormLabel>每周最多工时</FormLabel>
                  <Input
                    type="number"
                    value={formData.maxWeeklyHours}
                    onChange={(e) => setFormData({ ...formData, maxWeeklyHours: parseInt(e.target.value) || 40 })}
                  />
                </FormControl>
              </HStack>
              <FormControl>
                <FormLabel>简介</FormLabel>
                <Textarea
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  placeholder="请输入简介"
                  rows={3}
                />
              </FormControl>
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleCreate}>
              保存
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>

      <Modal isOpen={isScheduleOpen} onClose={onScheduleClose} size="lg">
        <ModalOverlay />
        <ModalContent>
          <ModalHeader>排班设置 - {selectedStylist?.name}</ModalHeader>
          <ModalCloseButton />
          <ModalBody>
            <VStack spacing={4}>
              {scheduleForm.map((schedule, index) => (
                <HStack
                  key={schedule.dayOfWeek}
                  w="100%"
                  spacing={4}
                  align="center"
                  opacity={schedule.isWorkingDay ? 1 : 0.5}
                >
                  <Text w="50px" fontWeight="medium">
                    {dayLabels[schedule.dayOfWeek]}
                  </Text>
                  <FormControl display="flex" alignItems="center" w="100px">
                    <Checkbox
                      isChecked={schedule.isWorkingDay}
                      onChange={(e) => {
                        const newSchedule = [...scheduleForm]
                        newSchedule[index].isWorkingDay = e.target.checked
                        setScheduleForm(newSchedule)
                      }}
                      size="md"
                      colorScheme="brand"
                    >
                      <Text ml={1} fontSize="sm">
                        上班
                      </Text>
                    </Checkbox>
                  </FormControl>
                  {schedule.isWorkingDay && (
                    <>
                      <Input
                        type="time"
                        value={schedule.startTime}
                        onChange={(e) => {
                          const newSchedule = [...scheduleForm]
                          newSchedule[index].startTime = e.target.value
                          setScheduleForm(newSchedule)
                        }}
                      />
                      <Text>-</Text>
                      <Input
                        type="time"
                        value={schedule.endTime}
                        onChange={(e) => {
                          const newSchedule = [...scheduleForm]
                          newSchedule[index].endTime = e.target.value
                          setScheduleForm(newSchedule)
                        }}
                      />
                    </>
                  )}
                </HStack>
              ))}
            </VStack>
          </ModalBody>
          <ModalFooter>
            <Button variant="ghost" mr={3} onClick={onScheduleClose}>
              取消
            </Button>
            <Button colorScheme="brand" onClick={handleSaveSchedule}>
              保存
            </Button>
          </ModalFooter>
        </ModalContent>
      </Modal>
    </VStack>
  )
}

export default Stylists
