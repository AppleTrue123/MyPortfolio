export interface Profile {
  id: string;
  name: string;
  title: string;
  bio: string;
  skills: string[];
  socialLinks: {
    github?: string;
    linkedin?: string;
    twitter?: string;
    email?: string;
    website?: string;
  };
  avatar?: string;
  location?: string;
  experience?: string;
  education?: string[];
  certifications?: string[];
}

