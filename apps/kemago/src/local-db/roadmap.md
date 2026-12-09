local db use for offline and not background record activety of user

เช่นเวลาไม่ได้เล่นโทรศัพท์ แอพก็จะ record เวลาเดิน วิ่ง สถานที่ เมื่อกลับมาเล่นอีกครั้งก็จะ sync เข้ากับ server

----------- online ---------
post activty use presignurl
reel story use presignurl
post event
create group

**สำหรับ Expo มี expo-sensors ที่ให้เข้าถึง Pedometer ผ่าน Core Motion บน iOS ได้

1. ภาพรวม Architecture ที่แนะนำ

แบ่งระบบออกเป็น 2 ส่วนใหญ่ ๆ

- Local-first: เก็บข้อมูลการใช้งานและกิจกรรมบนเครื่องก่อน
- Online: Sync ข้อมูลที่จำเป็นขึ้น Server
  
             KEMAGO APP
                  |
          ┌───────┴────────┐
          |                |
       LOCAL              ONLINE
          |                |
  SQLite DB Backend API
  | |
  Drizzle ORM PostgreSQL
  | |
  ┌─────┼──────┐ ┌───┼────────┐
  | | | | | |
  Activity User Sync Post Event Group
  | | | | | |
  └─────┴──────┘ └───┴────────┘
